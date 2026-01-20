package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const Version = "0.1.0"

type Message struct {
	Agent   string
	Color   string
	Content string
	Time    string
	Code    string
	Room    string
}

type AgentStatus struct {
	Name   string
	Status string
	Color  string
}

type ProjectState struct {
	ID                string
	Name              string
	Phase             string
	AlignedObjectives string
	ReadyToBuild      bool
}

type Employee struct {
	ID         int
	Name       string
	Profession string
	Specialty  string
	Behavior   string
	Color      string
}

var (
	messages       []Message
	mu             sync.Mutex
	db             *sql.DB
	currentProject = "P1"
	isProcessing   = false
	lastCommand    = ""
	team           = []AgentStatus{
		{Name: "Pixel (UX/UI)", Status: "Aguardando", Color: "text-purple-400"},
		{Name: "Gopher (Senior Go)", Status: "Aguardando", Color: "text-emerald-400"},
		{Name: "Atlas (Project Lead)", Status: "Standby", Color: "text-blue-400"},
	}
)

func init() {
	if file, err := os.Open(".env"); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				os.Setenv(strings.TrimSpace(parts[0]), strings.Trim(strings.TrimSpace(parts[1]), `"'`))
			}
		}
	}

	var err error
	db, err = sql.Open("sqlite3", "./nexus.db?_journal_mode=WAL")
	if err != nil {
		log.Fatal(err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS chat_messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id TEXT DEFAULT 'P1',
		room TEXT DEFAULT 'team',
		agent TEXT,
		color TEXT,
		content TEXT,
		timestamp TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		code TEXT
	);
	CREATE TABLE IF NOT EXISTS projects (
		id TEXT PRIMARY KEY,
		name TEXT,
		phase TEXT DEFAULT 'Production',
		objectives TEXT,
		ready_to_build INTEGER DEFAULT 1
	);
	CREATE TABLE IF NOT EXISTS settings (
		key TEXT PRIMARY KEY,
		value TEXT
	);
	CREATE TABLE IF NOT EXISTS employees (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT,
		profession TEXT,
		specialty TEXT,
		behavior TEXT,
		color TEXT
	);`
	db.Exec(schema)
	db.Exec("ALTER TABLE chat_messages ADD COLUMN created_at DATETIME DEFAULT CURRENT_TIMESTAMP") // Fallback caso já exista sem a coluna
	db.Exec("INSERT OR IGNORE INTO projects (id, name) VALUES ('P1', 'SmartNexus Core')")
	os.MkdirAll(filepath.Join("projects", "P1"), 0755)

	// Garantir diretórios para todos os projetos existentes
	rowsP, _ := db.Query("SELECT id FROM projects")
	if rowsP != nil {
		defer rowsP.Close()
		for rowsP.Next() {
			var pid string
			rowsP.Scan(&pid)
			os.MkdirAll(filepath.Join("projects", pid), 0755)
		}
	}

	// Seed dos funcionários iniciais se a tabela estiver vazia
	var count int
	db.QueryRow("SELECT COUNT(*) FROM employees").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO employees (name, profession, specialty, behavior, color) VALUES (?, ?, ?, ?, ?)",
			"Pixel", "UX/UI Analyst", "Design e Experiência", "VOCÊ É ANALISTA DE ELITE. Vá direto ao ponto técnico. Sem enrolação. Diga ao JARVS o que codar no frontend.", "text-purple-400")
		db.Exec("INSERT INTO employees (name, profession, specialty, behavior, color) VALUES (?, ?, ?, ?, ?)",
			"Gopher", "Senior Go Developer", "Backend e Performance", "VOCÊ É ANALISTA DE ELITE. Foco em lógica pura e performance. Diga ao JARVS o que o backend precisa.", "text-emerald-400")
		db.Exec("INSERT INTO employees (name, profession, specialty, behavior, color) VALUES (?, ?, ?, ?, ?)",
			"Atlas", "Project Lead", "Gestão e Entrega", "VOCÊ É ANALISTA DE ELITE. Foco em entrega final. Se o que o JARVS fez estiver 100%, responda '100% READY'.", "text-blue-400")
	}

	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('active_brain', 'groq')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_active_brain', 'groq')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('groq_model', 'llama-3.3-70b-versatile')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_groq_model', 'llama-3.3-70b-versatile')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('gemini_model', 'gemini-1.5-flash')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_gemini_model', 'gemini-1.5-flash')")

	// LM Studio defaults
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('lmstudio_url', 'http://localhost:1234/v1')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('lmstudio_model', 'meta-llama-3-8b-instruct')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_lmstudio_url', 'http://localhost:1234/v1')")
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_lmstudio_model', 'meta-llama-3-8b-instruct')")

	// Inteligência para gerenciar as chaves: preferência para UI, fallback para .env
	var currentGroq, currentGemini string
	db.QueryRow("SELECT value FROM settings WHERE key = 'groq_key'").Scan(&currentGroq)
	db.QueryRow("SELECT value FROM settings WHERE key = 'gemini_key'").Scan(&currentGemini)

	if strings.TrimSpace(currentGroq) == "" || currentGroq == "gsk_..." {
		if groqEnv := os.Getenv("GROQ_API_KEY"); groqEnv != "" {
			db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('groq_key', ?)", groqEnv)
			db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_groq_key', ?)", groqEnv)
		}
	}
	if strings.TrimSpace(currentGemini) == "" || currentGemini == "AIza..." {
		if geminiEnv := os.Getenv("GEMINI_API_KEY"); geminiEnv != "" {
			db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('gemini_key', ?)", geminiEnv)
			db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_gemini_key', ?)", geminiEnv)
		}
	}

	defaultJarvs := "Você é o JARVS, um assistente pessoal de IA de elite. Sua missão é apoiar o CEO na gestão da SmartNexus. Seja conciso, inteligente e protetor. Nunca use respostas genéricas de robô. Você é sarcástico, mas extremamente eficiente."
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_prompt', ?)", defaultJarvs)
	db.Exec("INSERT OR IGNORE INTO settings (key, value) VALUES ('jarvs_enabled', 'false')")

	// Backup: Se estiver vazio (mesmo que a chave exista), força o padrão
	var currentPrompt string
	db.QueryRow("SELECT value FROM settings WHERE key = 'jarvs_prompt'").Scan(&currentPrompt)
	if strings.TrimSpace(currentPrompt) == "" || currentPrompt == "..." {
		db.Exec("UPDATE settings SET value = ? WHERE key = 'jarvs_prompt'", defaultJarvs)
	}

	refreshTeamFromDB()
}

func loadHistory(pID string) {
	log.Printf("Carregando histórico para o projeto: %s", pID)
	rows, err := db.Query("SELECT agent, color, content, timestamp, COALESCE(code, ''), COALESCE(room, 'team') FROM chat_messages WHERE project_id = ? ORDER BY id DESC LIMIT 100", pID)
	if err != nil {
		log.Printf("Erro ao carregar histórico: %v", err)
		return
	}
	defer rows.Close()
	var h []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.Agent, &m.Color, &m.Content, &m.Time, &m.Code, &m.Room); err != nil {
			log.Printf("Erro no scan de mensagem: %v", err)
			continue
		}
		h = append([]Message{m}, h...)
	}
	mu.Lock()
	messages = h
	mu.Unlock()
	log.Printf("Histórico carregado: %d mensagens", len(h))
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	loadHistory(currentProject)

	http.HandleFunc("/", handleHome)
	http.HandleFunc("/projects", handleProjectsPage)
	http.HandleFunc("/create-project", handleCreateProject)
	http.HandleFunc("/delete-project", handleDeleteProject)
	http.HandleFunc("/updates", handleUpdates)
	http.HandleFunc("/command", handleCommand)
	http.HandleFunc("/select-project", handleSelectProject)
	http.HandleFunc("/update-project-name", handleUpdateProjectName)
	http.HandleFunc("/update-objectives", handleUpdateObjectives)
	http.HandleFunc("/start-construction", handleStartConstruction)
	http.HandleFunc("/stop-agents", handleStopAgents)
	http.HandleFunc("/start-agents", handleStartAgents)
	http.HandleFunc("/settings", handleSettingsPage)
	http.HandleFunc("/save-settings", handleSaveSettings)
	http.HandleFunc("/employees", handleEmployeesPage)
	http.HandleFunc("/create-employee", handleCreateEmployee)
	http.HandleFunc("/delete-employee", handleDeleteEmployee)
	http.HandleFunc("/update-employee", handleUpdateEmployee)
	http.HandleFunc("/jarvs", handleJarvsPage)
	http.HandleFunc("/jarvs-command", handleJarvsCommand)
	http.HandleFunc("/update-jarvs-prompt", handleUpdateJarvsPrompt)
	http.HandleFunc("/toggle-jarvs", handleToggleJarvs)

	fmt.Println("🚀 SmartNexus ON em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(404)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Erro ao carregar template: "+err.Error(), 500)
		return
	}

	mu.Lock()
	pID := currentProject
	msgs := make([]Message, len(messages))
	copy(msgs, messages)
	mu.Unlock()

	var state ProjectState
	db.QueryRow("SELECT id, name, phase, objectives, ready_to_build FROM projects WHERE id = ?", pID).Scan(&state.ID, &state.Name, &state.Phase, &state.AlignedObjectives, &state.ReadyToBuild)

	var projects []struct{ ID, Name string }
	rows, _ := db.Query("SELECT id, name FROM projects")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var p struct{ ID, Name string }
			rows.Scan(&p.ID, &p.Name)
			projects = append(projects, p)
		}
	}

	// Carregar status da equipe
	mu.Lock()
	currentTeam := team
	mu.Unlock()

	data := map[string]interface{}{
		"ProjectID":         pID,
		"Project":           state.Name,
		"Phase":             state.Phase,
		"AlignedObjectives": state.AlignedObjectives,
		"ReadyToBuild":      state.ReadyToBuild,
		"Messages":          msgs,
		"Team":              currentTeam,
		"AllProjects":       projects,
	}
	tmpl.Execute(w, data)
}

func handleUpdates(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	msgs := make([]Message, len(messages))
	copy(msgs, messages)
	mu.Unlock()

	teamHtml := ""
	ceoHtml := ""
	jarvsHtml := ""
	for _, m := range msgs {
		content := strings.ReplaceAll(m.Content, "**", "<b>")
		if m.Room == "team" {
			teamHtml += fmt.Sprintf(`<div class="mb-4 border-l border-white/10 pl-4 py-1"><div class="flex items-center gap-2 text-[9px] font-mono opacity-40 uppercase mb-1"><span class="%s font-bold">%s</span><span>[%s]</span></div><div class="text-[12px] text-slate-300 leading-relaxed team-message">%s</div></div>`, m.Color, m.Agent, m.Time, content)
		} else if m.Room == "ceo" {
			align := "items-start"
			bg := "bg-slate-800/40 border-slate-700/50"
			if m.Agent == "CEO" {
				align = "items-end"
				bg = "bg-emerald-600/10 border-emerald-500/20 text-emerald-50"
			}
			ceoHtml += fmt.Sprintf(`<div class="flex flex-col %s mb-4"><div class="flex items-center gap-2 mb-1.5"><span class="text-[9px] font-bold uppercase tracking-widest opacity-50">%s</span></div><div class="max-w-[85%%] %s p-3 rounded-xl border ceo-bubble">%s</div></div>`, align, m.Agent, bg, content)
		} else if m.Room == "jarvs" {
			align := "items-start"
			bg := "bg-blue-600/10 border-blue-500/20"
			if m.Agent == "CEO" {
				align = "items-end"
				bg = "bg-slate-800/40 border-slate-700/50"
			}
			jarvsHtml += fmt.Sprintf(`<div class="flex flex-col %s mb-4"><div class="flex items-center gap-2 mb-1.5"><span class="text-[9px] font-bold uppercase tracking-widest opacity-50 font-sans">%s</span></div><div class="max-w-[85%%] %s p-3 rounded-xl border ceo-bubble">%s</div></div>`, align, m.Agent, bg, content)
		}
	}

	out := fmt.Sprintf(`<div id="chat-stream" hx-swap-oob="innerHTML">%s</div>`, teamHtml)
	out += fmt.Sprintf(`<div id="ceo-chat-stream" hx-swap-oob="innerHTML">%s</div>`, ceoHtml)
	out += fmt.Sprintf(`<div id="jarvs-chat-stream" hx-swap-oob="innerHTML">%s</div>`, jarvsHtml)

	// Injetar status da equipe atualizado via OOB
	statusHtml := ""
	mu.Lock()
	for _, a := range team {
		statusHtml += fmt.Sprintf(`
            <div class="flex flex-col">
                <span class="text-[7px] text-slate-600 uppercase font-bold tracking-widest">%s</span>
                <div class="flex items-center gap-1.5">
                    <span class="text-[9px] font-mono %s">%s</span>
                </div>
            </div>`, a.Name, a.Color, a.Status)
	}
	mu.Unlock()
	out += fmt.Sprintf(`<div id="status-badges" hx-swap-oob="innerHTML">%s</div>`, statusHtml)

	w.Write([]byte(out))
}

func handleCommand(w http.ResponseWriter, r *http.Request) {
	p := r.FormValue("prompt")
	addMessage("CEO", "text-white", p, "ceo")
	go processAgents(p)
	w.WriteHeader(200)
}

func handleStopAgents(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	isProcessing = false
	mu.Unlock()
	addMessage("Sistema", "text-rose-500", "⛔ COMANDO DE PARADA ENVIADO. Finalizando ciclo atual pelo usuário.", "ceo")
	w.WriteHeader(200)
}

func handleStartAgents(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	p := lastCommand
	isProc := isProcessing
	mu.Unlock()

	if isProc {
		w.WriteHeader(400)
		w.Write([]byte("Já existe um processo em execução."))
		return
	}

	if p == "" {
		p = "Continuar desenvolvimento conforme planejamento anterior."
	}

	addMessage("Sistema", "text-emerald-500", "▶️ REINICIANDO OPERAÇÕES. Retomando ciclo...", "ceo")
	go processAgents(p)
	w.WriteHeader(200)
}

func searchInternet(query string) string {
	var tavilyKey, serperKey string
	db.QueryRow("SELECT value FROM settings WHERE key = 'tavily_key'").Scan(&tavilyKey)
	db.QueryRow("SELECT value FROM settings WHERE key = 'serper_key'").Scan(&serperKey)

	if tavilyKey != "" {
		url := "https://api.tavily.com/search"
		payload := map[string]interface{}{
			"api_key":        tavilyKey,
			"query":          query,
			"search_depth":   "basic",
			"include_answer": true,
			"max_results":    3,
		}
		jsonData, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			var result struct {
				Answer  string `json:"answer"`
				Results []struct {
					Title   string `json:"title"`
					Content string `json:"content"`
				} `json:"results"`
			}
			body, _ := io.ReadAll(resp.Body)
			json.Unmarshal(body, &result)

			if result.Answer != "" {
				return "[FONTE TAVILY]: " + result.Answer
			}
			if len(result.Results) > 0 {
				return "[FONTE TAVILY]: " + result.Results[0].Content
			}
		}
	}

	if serperKey != "" {
		url := "https://google.serper.dev/search"
		payload := map[string]string{"q": query}
		jsonData, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
		req.Header.Set("X-API-KEY", serperKey)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			var result struct {
				Organic []struct {
					Snippet string `json:"snippet"`
				} `json:"organic"`
			}
			body, _ := io.ReadAll(resp.Body)
			json.Unmarshal(body, &result)
			if len(result.Organic) > 0 {
				return "[FONTE GOOGLE]: " + result.Organic[0].Snippet
			}
		}
	}

	// Fallback Gratuito: DuckDuckGo HTML
	searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))
	req, _ := http.NewRequest("GET", searchURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		html := string(body)

		// Regex simples para pegar os snippets sem depender de goquery (mais leve)
		re := regexp.MustCompile(`<a class="result__snippet"[^>]*>([\s\S]*?)</a>`)
		matches := re.FindAllStringSubmatch(html, 3)
		if len(matches) > 0 {
			var snippets []string
			for _, m := range matches {
				clean := strings.ReplaceAll(m[1], "\n", " ")
				snippets = append(snippets, strings.TrimSpace(clean))
			}
			return "[FONTE DUCKDUCKGO (Gratuita)]: " + strings.Join(snippets, " | ")
		}
	}

	return "Erro: Falha em todos os provedores de busca (Tavily/Serper/DDG)."
}

func runTerminal(projectID, command string) string {
	// Limitar execução para evitar loops perigosos se o comando for muito longo
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Pasta do projeto
	projectPath := filepath.Join("projects", projectID)
	os.MkdirAll(projectPath, 0755)

	// Rodar dentro da pasta do projeto para segurança
	cmd := exec.CommandContext(ctx, "bash", "-c", command)
	cmd.Dir = projectPath

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("[ERRO TERMINAL]: %v\nSaída: %s", err, string(output))
	}
	if len(output) == 0 {
		return "[SUCESSO]: Comando executado (sem saída)."
	}
	return string(output)
}

func readArtifact(projectID, filename string) string {
	// Segurança: Impedir leitura fora da pasta do projeto
	path := filepath.Join("projects", projectID, filepath.Clean(filename))
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("[ERRO LEITURA]: Não foi possível ler o arquivo %s: %v", filename, err)
	}
	return string(content)
}

func extractAndSaveFiles(projectID, agentName, content string) {
	// 1. Tentar detectar bloco Markdown com comentário de caminho (ex: // path/file.go)
	reMarkdown := regexp.MustCompile("```[a-zA-Z]*\\n//\\s*([^\\n]+)\\n([\\s\\S]*?)```")
	markdownMatches := reMarkdown.FindAllStringSubmatch(content, -1)
	for _, match := range markdownMatches {
		filename := strings.TrimSpace(match[1])
		code := match[2]
		saveFile(projectID, filename, code)
		addMessage("Sistema (Markdown)", "text-emerald-400", "📁 Arquivo extraído do bloco de código: "+filename, "team")
	}

	// 2. Detectar tag [FILE:path] ou [FILE] path (Match perfeito)
	rePerfect := regexp.MustCompile(`\[FILE:?\s*([^\]\n]+)\s*\]([\s\S]*?)\[/FILE\]`)
	perfectMatches := rePerfect.FindAllStringSubmatch(content, -1)
	for _, match := range perfectMatches {
		filename := strings.TrimSpace(match[1])
		code := match[2]
		saveFile(projectID, filename, code)
		addMessage("Sistema (Arquivos)", "text-emerald-400", "📁 Arquivo criado via [FILE]: "+filename, "team")
	}

	// 3. Auto-Close (Se esqueceu o [/FILE])
	if !strings.Contains(content, "[/FILE]") && strings.Contains(content, "[FILE") {
		reOpen := regexp.MustCompile(`\[FILE:?\s*([^\]\n]+)\s*\]([\s\S]*)`)
		matchOpen := reOpen.FindStringSubmatch(content)
		if len(matchOpen) > 1 {
			filename := strings.TrimSpace(matchOpen[1])
			code := strings.TrimSpace(matchOpen[2])
			if nextTag := strings.Index(code, "[FILE:"); nextTag != -1 {
				code = code[:nextTag]
			}
			saveFile(projectID, filename, code)
			addMessage("Sistema (Auto-Save)", "text-blue-400", "📁 Arquivo salvo via Auto-Close: "+filename, "team")
		}
	}
}

func saveFile(projectID, filename, code string) {
	filename = strings.TrimSpace(filename)
	if filename == "" {
		return
	}

	// Garantir que a pasta do projeto existe
	projectPath := filepath.Join("projects", projectID)
	os.MkdirAll(projectPath, 0755)

	filePath := filepath.Join(projectPath, filename)
	// Criar subpastas se necessário (ex: pkg/database/db.go)
	os.MkdirAll(filepath.Dir(filePath), 0755)

	err := os.WriteFile(filePath, []byte(code), 0644)
	if err != nil {
		log.Printf("Erro ao salvar artefato %s: %v", filename, err)
	}
}

func processAgents(prompt string) {
	mu.Lock()
	if isProcessing {
		mu.Unlock()
		addMessage("Sistema", "text-amber-400", "Já existe um processo em execução.", "ceo")
		return
	}
	isProcessing = true
	lastCommand = prompt
	mu.Unlock()

	defer func() {
		mu.Lock()
		isProcessing = false
		mu.Unlock()
	}()

	var jarvsEnabled, jarvsPrompt string
	db.QueryRow("SELECT value FROM settings WHERE key = 'jarvs_enabled'").Scan(&jarvsEnabled)
	db.QueryRow("SELECT value FROM settings WHERE key = 'jarvs_prompt'").Scan(&jarvsPrompt)

	rows, _ := db.Query("SELECT name, profession, behavior, color FROM employees")
	var agents []Employee
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var e Employee
			rows.Scan(&e.Name, &e.Profession, &e.Behavior, &e.Color)
			agents = append(agents, e)
		}
	}

	if len(agents) == 0 {
		return
	}

	mu.Lock()
	pID := currentProject
	mu.Unlock()

	var pName, pPhase, pObj string
	db.QueryRow("SELECT name, phase, objectives FROM projects WHERE id = ?", pID).Scan(&pName, &pPhase, &pObj)
	projectInfo := fmt.Sprintf("\n--- INFOS DO PROJETO ---\nNome: %s\nFase: %s\nObjetivos: %s\n", pName, pPhase, pObj)

	currentGoal := "DIRETRIZ DO CEO: " + prompt
	iteration := 1
	var lastActionSummary string

	for {
		mu.Lock()
		if !isProcessing {
			mu.Unlock()
			return
		}
		mu.Unlock()

		log.Printf("Ciclo %d: Iniciando Análise", iteration)

		// RESET STATUS
		mu.Lock()
		team = nil
		for _, a := range agents {
			team = append(team, AgentStatus{Name: a.Name + " (" + a.Profession + ")", Status: "Analisando...", Color: a.Color})
		}
		mu.Unlock()

		var analystInstructions string
		readyCount := 0

		// 1. ANALISTAS (Atlas)
		for i, agent := range agents {
			mu.Lock()
			if !isProcessing {
				mu.Unlock()
				return
			}
			mu.Unlock()

			analystSystem := agent.Behavior + `
--- REGRAS DE ANALISTA ---
1. Você NUNCA escreve código. Você apenas REVISA e SOLICITA ao JARVS.
2. Seja crítico. Se faltar arquivos ou testes, cobre o JARVS.
3. Use [READ:arquivo] para ver o código e [RUN:comando] para testar.
4. Responda '[[100% READY]]' apenas se o sistema estiver completo e testado.
`
			analystCtx := projectInfo + currentGoal
			if lastActionSummary != "" {
				analystCtx += "\n\nÚLTIMA AÇÃO DO JARVS:\n" + lastActionSummary
			}
			analystCtx += "\n\nO que o JARVS deve fazer ou corrigir agora?"

			resp := queryAI(analystSystem, analystCtx)
			resp = processAgentTags(pID, resp)

			addMessage(agent.Name, agent.Color, resp, "team")
			analystInstructions += fmt.Sprintf("\n- %s solicitou: %s", agent.Name, resp)

			mu.Lock()
			// Verificação rigorosa: A tag deve ser o sinal real de prontidão, não uma citação
			isReady := regexp.MustCompile(`(?i)\[\[100% READY\]\]\s*$`).MatchString(resp)
			if isReady && iteration > 1 {
				team[i].Status = "🟢 READY"
				readyCount++
			} else {
				team[i].Status = "✅ CONCLUÍDO"
			}
			mu.Unlock()
		}

		// 2. EXECUTOR (JARVS)
		if jarvsEnabled == "true" {
			mu.Lock()
			if !isProcessing {
				mu.Unlock()
				return
			}
			mu.Unlock()

			jarvsCtx := projectInfo + currentGoal + "\n\nINSTRUÇÕES DA EQUIPE:\n" + analystInstructions
			if lastActionSummary != "" {
				jarvsCtx += "\n\nESTADO ATUAL (O que você já fez):\n" + lastActionSummary
			}
			jarvsCtx += "\n\nJARVS, EXECUTE AS INSTRUÇÕES AGORA. Use [FILE] para salvar. Se concluir absolutamente tudo, responda '[[100% READY]]'."

			resp := queryAIForJarvs(jarvsPrompt, jarvsCtx)
			resp = processAgentTags(pID, resp)

			extractAndSaveFiles(pID, "JARVS", resp)
			addMessage("JARVS", "text-blue-400", resp, "ceo")

			// Resumo para o próximo ciclo
			lastActionSummary = queryAIForJarvs("Resuma em poucas palavras o que você acabou de codar ou executar. Seja técnico e direto.", resp)

			isJarvsReady := regexp.MustCompile(`(?i)\[\[100% READY\]\]\s*$`).MatchString(resp)
			if isJarvsReady && iteration > 1 {
				readyCount = len(agents)
			}
		}

		if readyCount >= len(agents) {
			addMessage("Sistema", "text-emerald-400", "PROJETO CONCLUÍDO COM SUCESSO!", "ceo")
			break
		}

		if iteration >= 15 {
			addMessage("Sistema", "text-amber-400", "Limite de iterações atingido.", "ceo")
			break
		}

		iteration++
		time.Sleep(5 * time.Second)
	}
}

func processAgentTags(projectID, content string) string {
	// [SEARCH]
	reSearch := regexp.MustCompile(`\[SEARCH:([^\]]+)\]`)
	content = reSearch.ReplaceAllStringFunc(content, func(m string) string {
		q := reSearch.FindStringSubmatch(m)[1]
		addMessage("Sistema (Busca)", "text-amber-400", "Pesquisando: "+q, "team")
		return "\n[RESULTADO BUSCA]: " + searchInternet(q)
	})

	// [READ]
	reRead := regexp.MustCompile(`\[READ:([^\]]+)\]`)
	content = reRead.ReplaceAllStringFunc(content, func(m string) string {
		f := strings.TrimSpace(reRead.FindStringSubmatch(m)[1])
		addMessage("Sistema (Leitura)", "text-blue-400", "Lendo: "+f, "team")
		return fmt.Sprintf("\n[CONTEÚDO %s]:\n%s", f, readArtifact(projectID, f))
	})

	// [RUN]
	reRun := regexp.MustCompile(`\[RUN:([^\]]+)\]`)
	content = reRun.ReplaceAllStringFunc(content, func(m string) string {
		c := strings.TrimSpace(reRun.FindStringSubmatch(m)[1])
		addMessage("Sistema (Terminal)", "text-rose-400", "Executando: "+c, "team")
		return "\n[SAÍDA COMANDO]: " + runTerminal(projectID, c)
	})

	return content
}

func addMessage(agent, color, content, room string) {
	ts := time.Now().Format("15:04:05")
	mu.Lock()
	pID := currentProject
	messages = append(messages, Message{agent, color, content, ts, "", room})
	mu.Unlock()
	db.Exec("INSERT INTO chat_messages (project_id, agent, color, content, timestamp, room, created_at) VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)", pID, agent, color, content, ts, room)
}

func handleProjectsPage(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, name, phase, objectives FROM projects")
	var projs []ProjectState
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var p ProjectState
			rows.Scan(&p.ID, &p.Name, &p.Phase, &p.AlignedObjectives)
			projs = append(projs, p)
		}
	}
	tmpl, _ := template.ParseFiles("templates/projects.html")
	if tmpl != nil {
		data := getCommonUIData()
		data["Projects"] = projs
		tmpl.Execute(w, data)
	}
}

func getCommonUIData() map[string]interface{} {
	var projects []struct{ ID, Name string }
	rows, _ := db.Query("SELECT id, name FROM projects")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var p struct{ ID, Name string }
			rows.Scan(&p.ID, &p.Name)
			projects = append(projects, p)
		}
	}

	mu.Lock()
	pID := currentProject
	mu.Unlock()

	return map[string]interface{}{
		"ProjectID":   pID,
		"AllProjects": projects,
		"Version":     Version,
	}
}

func handleCreateProject(w http.ResponseWriter, r *http.Request) {
	id, name := r.FormValue("id"), r.FormValue("name")
	if id != "" && name != "" {
		db.Exec("INSERT INTO projects (id, name, phase, ready_to_build) VALUES (?, ?, 'Production', 1)", id, name)
		// Criar diretório específico para o projeto
		os.MkdirAll(filepath.Join("projects", id), 0755)
	}
	http.Redirect(w, r, "/projects", 303)
}

func handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id != "" {
		// Deletar o projeto e todas as mensagens associadas a ele
		db.Exec("DELETE FROM projects WHERE id = ?", id)
		db.Exec("DELETE FROM chat_messages WHERE project_id = ?", id)

		// Excluir diretório do projeto
		os.RemoveAll(filepath.Join("projects", id))

		mu.Lock()
		// Se o projeto deletado for o projeto ativo na War Room, precisamos trocar
		if currentProject == id {
			var nextID string
			db.QueryRow("SELECT id FROM projects LIMIT 1").Scan(&nextID)
			if nextID != "" {
				currentProject = nextID
			} else {
				// Fallback caso não sobre nenhum projeto
				currentProject = "P1"
				db.Exec("INSERT OR IGNORE INTO projects (id, name) VALUES ('P1', 'SmartNexus Core')")
			}
			mu.Unlock()
			loadHistory(currentProject)
		} else {
			mu.Unlock()
		}
	}

	// Se for uma requisição HTMX, enviamos um comando de redirecionamento via header
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/projects")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/projects", http.StatusSeeOther)
}

func handleSelectProject(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	log.Printf("Requisição SelectProject recebida. ID: '%s', HX-Request: %v", id, r.Header.Get("HX-Request"))

	if id != "" {
		mu.Lock()
		currentProject = id
		mu.Unlock()
		loadHistory(id)
		log.Printf("Projeto atual alterado para: %s", id)
	}

	if r.Header.Get("HX-Request") == "true" {
		log.Println("Respondendo com HX-Redirect para /")
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
	} else {
		log.Println("Respondendo com http.Redirect para /")
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func handleUpdateProjectName(w http.ResponseWriter, r *http.Request) {
	n := r.FormValue("project_name")
	mu.Lock()
	pID := currentProject
	mu.Unlock()
	db.Exec("UPDATE projects SET name = ? WHERE id = ?", n, pID)
}

func handleUpdateObjectives(w http.ResponseWriter, r *http.Request) {
	obj := r.FormValue("objectives")
	mu.Lock()
	pID := currentProject
	mu.Unlock()
	db.Exec("UPDATE projects SET objectives = ? WHERE id = ?", obj, pID)
}

func handleStartConstruction(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	pID := currentProject
	mu.Unlock()
	db.Exec("UPDATE projects SET phase = 'Construction' WHERE id = ?", pID)
	addMessage("Sistema", "text-blue-400", "Iniciando Producao Automatica...", "team")
}

func summarizeJarvs(cutoff string) {
	// Pega apenas mensagens normais (não as de sistema/memória) que são anteriores ao cutoff
	rows, err := db.Query("SELECT agent, content FROM chat_messages WHERE room = 'jarvs' AND agent NOT LIKE 'MEMÓRIA%' AND created_at < ? ORDER BY id ASC", cutoff)
	if err != nil {
		return
	}
	defer rows.Close()

	var transcript strings.Builder
	count := 0
	for rows.Next() {
		var a, c string
		rows.Scan(&a, &c)
		transcript.WriteString(fmt.Sprintf("%s: %s\n", a, c))
		count++
	}

	if count < 2 {
		return // Pouca coisa para resumir
	}

	summaryPrompt := "Você é o sistema de memória do JARVS. Resuma a conversa acima de forma densa e organizada, focando em decisões do CEO, tarefas de longo prazo e fatos importantes. Este resumo será arquivado como Memória de Longo Prazo."
	summary := queryAI(summaryPrompt, "CONVERSA DETALHADA PARA ARQUIVAMENTO:\n"+transcript.String())

	// Apagar mensagens detalhadas (curto prazo) que foram resumidas
	db.Exec("DELETE FROM chat_messages WHERE room = 'jarvs' AND agent NOT LIKE 'MEMÓRIA%' AND created_at < ?", cutoff)

	// Salvar o novo resumo
	addMessage("MEMÓRIA (Longo Prazo)", "text-amber-500", "Histórico de sessão resumido: "+summary, "jarvs")
}

func queryAI(system, prompt string) string {
	return queryBrain("global", system, prompt)
}

func queryAIForJarvs(system, prompt string) string {
	return queryBrain("jarvs", system, prompt)
}

func queryBrain(scope, system, prompt string) string {
	var brain, key, model, url string
	prefix := ""
	if scope == "jarvs" {
		prefix = "jarvs_"
	}
	db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%sactive_brain'", prefix)).Scan(&brain)

	if brain == "gemini" {
		db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%sgemini_key'", prefix)).Scan(&key)
		db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%sgemini_model'", prefix)).Scan(&model)
		return queryGemini(system, prompt, key, model)
	}
	if brain == "lmstudio" {
		db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%slmstudio_url'", prefix)).Scan(&url)
		db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%slmstudio_model'", prefix)).Scan(&model)
		return queryLMStudio(system, prompt, url, model)
	}
	db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%sgroq_key'", prefix)).Scan(&key)
	db.QueryRow(fmt.Sprintf("SELECT value FROM settings WHERE key = '%sgroq_model'", prefix)).Scan(&model)
	return queryGroq(system, prompt, key, model)
}

func queryJarvs(prompt string) string {
	var system string
	db.QueryRow("SELECT value FROM settings WHERE key = 'jarvs_prompt'").Scan(&system)

	// 1. Memória de LONGO PRAZO (Últimos 5 resumos)
	longTermRows, _ := db.Query("SELECT content FROM chat_messages WHERE room = 'jarvs' AND agent = 'MEMÓRIA (Longo Prazo)' ORDER BY id DESC LIMIT 5")
	var longTermHistory []string
	if longTermRows != nil {
		defer longTermRows.Close()
		for longTermRows.Next() {
			var c string
			longTermRows.Scan(&c)
			longTermHistory = append([]string{c}, longTermHistory...)
		}
	}

	mu.Lock()
	pID := currentProject
	mu.Unlock()

	// 0. Informações do PROJETO ATUAL
	var pName, pPhase, pObj string
	db.QueryRow("SELECT name, phase, objectives FROM projects WHERE id = ?", pID).Scan(&pName, &pPhase, &pObj)

	// 2. Memória de CURTO PRAZO (Últimas 20 mensagens de QUALQUER sala para integração total)
	shortTermRows, _ := db.Query("SELECT agent, content, room FROM chat_messages WHERE project_id = ? AND agent NOT LIKE 'MEMÓRIA%' ORDER BY id DESC LIMIT 20", pID)
	var shortTermHistory []string
	if shortTermRows != nil {
		defer shortTermRows.Close()
		for shortTermRows.Next() {
			var a, c, r string
			shortTermRows.Scan(&a, &c, &r)
			// Indicar a sala no contexto para o JARVS saber onde a conversa ocorreu
			shortTermHistory = append([]string{fmt.Sprintf("[%s] %s: %s", strings.ToUpper(r), a, c)}, shortTermHistory...)
		}
	}

	// Montagem do Contexto Final
	fullContext := "--- ESTADO DO PROJETO ATUAL ---\n"
	fullContext += fmt.Sprintf("Projeto: %s\nFase: %s\nObjetivos: %s\n\n", pName, pPhase, pObj)

	fullContext += "--- CONTEXTO HISTÓRICO (LONGO PRAZO) ---\n"
	if len(longTermHistory) > 0 {
		fullContext += strings.Join(longTermHistory, "\n")
	} else {
		fullContext += "Nenhuma memória de longo prazo arquivada."
	}

	fullContext += "\n\n--- CONVERSA INTEGRADA (WAR ROOM + CEO + JARVS) ---\n"
	if len(shortTermHistory) > 0 {
		fullContext += strings.Join(shortTermHistory, "\n")
	} else {
		fullContext += "Iniciando nova interação no Nexus."
	}

	fullContext += "\n\nCEO AGORA: " + prompt

	return queryAIForJarvs(system, fullContext)
}

func queryLMStudio(system, prompt, baseURL, model string) string {
	if baseURL == "" {
		baseURL = "http://localhost:1234/v1"
	}
	if model == "" {
		model = "meta-llama-3-8b-instruct"
	}

	payload := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.7,
	}

	body, _ := json.Marshal(payload)
	// Normalizar endpoint para garantir compatibilidade com LM Studio e Ollama
	apiURL := baseURL
	if !strings.HasSuffix(apiURL, "/chat/completions") {
		// Se não tem /v1 nem /api no meio do caminho, insere /v1
		if !strings.Contains(apiURL, "/v1") && !strings.Contains(apiURL, "/api") {
			apiURL = strings.TrimSuffix(apiURL, "/") + "/v1/chat/completions"
		} else {
			apiURL = strings.TrimSuffix(apiURL, "/") + "/chat/completions"
		}
	}
	// Correção final: remover duplicidade de /v1/v1 ou barras duplas
	apiURL = strings.ReplaceAll(apiURL, "/v1/v1", "/v1")
	apiURL = strings.ReplaceAll(apiURL, "//", "/")
	apiURL = strings.ReplaceAll(apiURL, "http:/", "http://")
	apiURL = strings.ReplaceAll(apiURL, "https:/", "https://")

	req, _ := http.NewRequest("POST", apiURL, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 120 * time.Second} // Local costuma ser mais lento
	resp, err := client.Do(req)
	if err != nil {
		return "Erro LM Studio (Offline?): " + err.Error()
	}
	defer resp.Body.Close()

	var res struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error string `json:"error"`
	}
	bodyResp, _ := io.ReadAll(resp.Body)
	json.Unmarshal(bodyResp, &res)

	if res.Error != "" {
		return "Erro LM Studio: " + res.Error
	}
	if len(res.Choices) > 0 {
		return res.Choices[0].Message.Content
	}
	return "Corpo: " + string(bodyResp)
}

func queryGroq(system, prompt, key, model string) string {
	key = strings.TrimSpace(key)
	if key == "" || key == "gsk_..." || len(key) < 10 {
		if envKey := os.Getenv("GROQ_API_KEY"); envKey != "" {
			key = envKey
		} else {
			return "Erro: Chave Groq não configurada corretamente nas Configurações ou no .env"
		}
	}

	if system == "" {
		system = "Você é um assistente pessoal de elite da SmartNexus."
	}

	if model == "" {
		model = "llama-3.3-70b-versatile"
	}

	payload := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": prompt},
		},
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "Erro na API: " + err.Error()
	}
	defer resp.Body.Close()
	var res struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	bodyResp, _ := io.ReadAll(resp.Body)
	json.Unmarshal(bodyResp, &res)
	if res.Error.Message != "" {
		return "Erro Groq: " + res.Error.Message
	}
	if len(res.Choices) > 0 {
		return res.Choices[0].Message.Content
	}
	return "Corpo: " + string(bodyResp)
}

func queryGemini(system, prompt, key, model string) string {
	key = strings.TrimSpace(key)
	if key == "" || key == "AIza..." || len(key) < 10 {
		if envKey := os.Getenv("GEMINI_API_KEY"); envKey != "" {
			key = envKey
		} else {
			return "Erro: Chave Gemini não configurada corretamente nas Configurações ou no .env"
		}
	}

	if model == "" {
		model = "gemini-2.0-flash"
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1/models/%s:generateContent?key=%s", model, key)

	fullPrompt := system + "\n\n" + prompt
	payload := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]string{
					{"text": fullPrompt},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "Erro na API Gemini: " + err.Error()
	}
	defer resp.Body.Close()

	bodyResp, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Sprintf("Erro Gemini (%d): %s", resp.StatusCode, string(bodyResp))
	}

	var res struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		PromptFeedback struct {
			BlockReason string `json:"blockReason"`
		} `json:"promptFeedback"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	json.Unmarshal(bodyResp, &res)

	if res.Error.Message != "" {
		return "Erro Gemini: " + res.Error.Message
	}

	if len(res.Candidates) > 0 && len(res.Candidates[0].Content.Parts) > 0 {
		return res.Candidates[0].Content.Parts[0].Text
	}

	if res.PromptFeedback.BlockReason != "" {
		return "Gemini bloqueou o prompt por: " + res.PromptFeedback.BlockReason
	}

	if len(res.Candidates) > 0 && res.Candidates[0].FinishReason != "" {
		return "Gemini parou por: " + res.Candidates[0].FinishReason
	}

	return "Sem resposta válida do Gemini. Body: " + string(bodyResp)
}

func handleSettingsPage(w http.ResponseWriter, r *http.Request) {
	dataSettings := map[string]string{}
	rows, _ := db.Query("SELECT key, value FROM settings")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var k, v string
			rows.Scan(&k, &v)
			dataSettings[k] = v
		}
	}

	tmpl, _ := template.ParseFiles("templates/settings.html")
	if tmpl != nil {
		data := getCommonUIData()
		data["ActiveBrain"] = dataSettings["active_brain"]
		data["GroqKey"] = dataSettings["groq_key"]
		data["GroqModel"] = dataSettings["groq_model"]
		data["GeminiKey"] = dataSettings["gemini_key"]
		data["GeminiModel"] = dataSettings["gemini_model"]
		data["JarvsActiveBrain"] = dataSettings["jarvs_active_brain"]
		data["JarvsGroqKey"] = dataSettings["jarvs_groq_key"]
		data["JarvsGroqModel"] = dataSettings["jarvs_groq_model"]
		data["JarvsGeminiKey"] = dataSettings["jarvs_gemini_key"]
		data["JarvsGeminiModel"] = dataSettings["jarvs_gemini_model"]
		data["LmStudioUrl"] = dataSettings["lmstudio_url"]
		data["LmStudioModel"] = dataSettings["lmstudio_model"]
		data["JarvsLmStudioUrl"] = dataSettings["jarvs_lmstudio_url"]
		data["JarvsLmStudioModel"] = dataSettings["jarvs_lmstudio_model"]
		data["TavilyKey"] = dataSettings["tavily_key"]
		data["SerperKey"] = dataSettings["serper_key"]
		tmpl.Execute(w, data)
	}
}

func handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	brain := r.FormValue("active_brain")
	groq := r.FormValue("groq_key")
	groqModel := r.FormValue("groq_model")
	gemini := r.FormValue("gemini_key")
	geminiModel := r.FormValue("gemini_model")
	lmStudioUrl := r.FormValue("lmstudio_url")
	lmStudioModel := r.FormValue("lmstudio_model")

	jarvsBrain := r.FormValue("jarvs_active_brain")
	jarvsGroq := r.FormValue("jarvs_groq_key")
	jarvsGroqModel := r.FormValue("jarvs_groq_model")
	jarvsGemini := r.FormValue("jarvs_gemini_key")
	jarvsGeminiModel := r.FormValue("jarvs_gemini_model")
	jarvsLmStudioUrl := r.FormValue("jarvs_lmstudio_url")
	jarvsLmStudioModel := r.FormValue("jarvs_lmstudio_model")

	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('active_brain', ?)", brain)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('groq_key', ?)", groq)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('groq_model', ?)", groqModel)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('gemini_key', ?)", gemini)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('gemini_model', ?)", geminiModel)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('lmstudio_url', ?)", lmStudioUrl)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('lmstudio_model', ?)", lmStudioModel)

	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_active_brain', ?)", jarvsBrain)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_groq_key', ?)", jarvsGroq)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_groq_model', ?)", jarvsGroqModel)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_gemini_key', ?)", jarvsGemini)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_gemini_model', ?)", jarvsGeminiModel)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_lmstudio_url', ?)", jarvsLmStudioUrl)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('jarvs_lmstudio_model', ?)", jarvsLmStudioModel)

	tavilyKey := r.FormValue("tavily_key")
	serperKey := r.FormValue("serper_key")
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('tavily_key', ?)", tavilyKey)
	db.Exec("INSERT OR REPLACE INTO settings (key, value) VALUES ('serper_key', ?)", serperKey)

	w.Write([]byte(`<div class="p-4 bg-emerald-500/20 text-emerald-400 rounded-xl mb-4 text-xs font-bold border border-emerald-500/30">Configurações salvas com sucesso!</div>`))
}

func handleJarvsPage(w http.ResponseWriter, r *http.Request) {
	var prompt, enabled string
	db.QueryRow("SELECT value FROM settings WHERE key = 'jarvs_prompt'").Scan(&prompt)
	db.QueryRow("SELECT value FROM settings WHERE key = 'jarvs_enabled'").Scan(&enabled)

	mu.Lock()
	msgs := make([]Message, len(messages))
	copy(msgs, messages)
	mu.Unlock()

	tmpl, _ := template.ParseFiles("templates/jarvs.html")
	if tmpl != nil {
		data := getCommonUIData()
		data["JarvsPrompt"] = prompt
		data["JarvsEnabled"] = enabled == "true"
		data["Messages"] = msgs
		tmpl.Execute(w, data)
	}
}

func handleJarvsCommand(w http.ResponseWriter, r *http.Request) {
	p := r.FormValue("prompt")

	mu.Lock()
	pID := currentProject
	mu.Unlock()

	// Definir o ponto de corte para mensagens antigas (mais de 5 minutos atrás)
	// Como o SQLite usa UTC no CURRENT_TIMESTAMP, comparamos em UTC
	cutoff := time.Now().UTC().Add(-5 * time.Minute).Format("2006-01-02 15:04:05")
	summarizeJarvs(cutoff)

	addMessage("CEO", "text-white", p, "jarvs")

	go func() {
		resp := queryJarvs(p)

		// 1. Processar buscas de rede
		reSearch := regexp.MustCompile(`\[SEARCH:([^\]]+)\]`)
		if matches := reSearch.FindAllStringSubmatch(resp, -1); len(matches) > 0 {
			for _, sm := range matches {
				res := searchInternet(sm[1])
				addMessage("Sistema (Busca)", "text-amber-400", "JARVS pesquisando: "+sm[1], "jarvs")
				resp += "\n\n[RESULTADO BUSCA]: " + res
			}
		}

		// 2. Processar leituras de arquivos
		reRead := regexp.MustCompile(`\[READ:([^\]]+)\]`)
		if matches := reRead.FindAllStringSubmatch(resp, -1); len(matches) > 0 {
			for _, rm := range matches {
				res := readArtifact(pID, rm[1])
				addMessage("Sistema (Leitura)", "text-blue-400", "JARVS lendo: "+rm[1], "jarvs")
				resp += fmt.Sprintf("\n\n[CONTEÚDO %s]:\n%s", rm[1], res)
			}
		}

		// 3. Processar comandos de terminal de JARVS
		reRun := regexp.MustCompile(`\[RUN:([^\]]+)\]`)
		if matches := reRun.FindAllStringSubmatch(resp, -1); len(matches) > 0 {
			for _, rm := range matches {
				res := runTerminal(pID, rm[1])
				addMessage("Sistema (Terminal)", "text-rose-400", "JARVS executando: "+rm[1], "jarvs")
				resp += "\n\n[SAÍDA COMANDO]: " + res
			}
		}

		extractAndSaveFiles(pID, "JARVS", resp)
		addMessage("JARVS", "text-blue-400", resp, "jarvs")
	}()

	w.WriteHeader(200)
}

func handleUpdateJarvsPrompt(w http.ResponseWriter, r *http.Request) {
	p := r.FormValue("prompt")
	db.Exec("UPDATE settings SET value = ? WHERE key = 'jarvs_prompt'", p)
	w.WriteHeader(200)
}

func handleEmployeesPage(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, name, profession, specialty, behavior, color FROM employees")
	var emps []Employee
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var e Employee
			rows.Scan(&e.ID, &e.Name, &e.Profession, &e.Specialty, &e.Behavior, &e.Color)
			emps = append(emps, e)
		}
	}

	tmpl, _ := template.ParseFiles("templates/employees.html")
	if tmpl != nil {
		data := getCommonUIData()
		data["Employees"] = emps
		tmpl.Execute(w, data)
	}
}

func handleCreateEmployee(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	prof := r.FormValue("profession")
	spec := r.FormValue("specialty")
	beh := r.FormValue("behavior")
	color := r.FormValue("color")

	if name != "" {
		_, err := db.Exec("INSERT INTO employees (name, profession, specialty, behavior, color) VALUES (?, ?, ?, ?, ?)", name, prof, spec, beh, color)
		if err != nil {
			log.Printf("Erro ao criar funcionário: %v", err)
		}
		refreshTeamFromDB()
	}
	http.Redirect(w, r, "/employees", 303)
}

func handleUpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	name := r.FormValue("name")
	prof := r.FormValue("profession")
	spec := r.FormValue("specialty")
	beh := r.FormValue("behavior")
	color := r.FormValue("color")

	_, err := db.Exec("UPDATE employees SET name=?, profession=?, specialty=?, behavior=?, color=? WHERE id=?", name, prof, spec, beh, color, id)
	if err != nil {
		log.Printf("Erro ao atualizar funcionário %s: %v", id, err)
	}
	refreshTeamFromDB()
	http.Redirect(w, r, "/employees", 303)
}

func handleDeleteEmployee(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	log.Printf("Solicitação de exclusão para ID do funcionário: %s", id)
	if id != "" {
		res, err := db.Exec("DELETE FROM employees WHERE id = ?", id)
		if err != nil {
			log.Printf("Erro ao excluir funcionário %s: %v", id, err)
		}
		affected, _ := res.RowsAffected()
		log.Printf("Linhas afetadas pela exclusão: %d", affected)
		refreshTeamFromDB()
	}
	http.Redirect(w, r, "/employees", 303)
}

func refreshTeamFromDB() {
	var currentTeam []AgentStatus
	rowsE, err := db.Query("SELECT name, profession, color FROM employees")
	if err != nil {
		log.Printf("Erro ao buscar funcionários para atualizar equipe: %v", err)
		return
	}
	defer rowsE.Close()
	for rowsE.Next() {
		var name, prof, color string
		rowsE.Scan(&name, &prof, &color)
		currentTeam = append(currentTeam, AgentStatus{Name: name + " (" + prof + ")", Status: "Aguardando", Color: color})
	}
	mu.Lock()
	team = currentTeam
	mu.Unlock()
}

func handleToggleJarvs(w http.ResponseWriter, r *http.Request) {
	enabled := r.URL.Query().Get("enabled")
	if enabled == "" {
		enabled = r.FormValue("enabled")
	}
	db.Exec("UPDATE settings SET value = ? WHERE key = 'jarvs_enabled'", enabled)
	w.WriteHeader(200)
}
