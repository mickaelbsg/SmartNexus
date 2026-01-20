# 🛡️ RELATÓRIO DE BUGS E RESOLUÇÕES: SMARTNEXUS

Este documento registra os desafios técnicos encontrados durante o desenvolvimento do **Protocolo Supremo** e as soluções aplicadas para garantir a resiliência do sistema.

---

### 1. Erro de Autenticação na API (401 Unauthorized)
- **Sintoma**: O sistema não gerava respostas dos agentes e retornava erro de autorização da Groq.
- **Causa**: A chave de API no arquivo `.env` continha aspas ou espaços extras, e o Go não as limpava automaticamente.
- **Resolução**: 
    - Implementação de um parser de `.env` manual com `strings.Trim(val, "\"'")`.
    - **EXTERMINAÇÃO DA SIMULAÇÃO (DECRETO CEO)**: O sistema de `getMockResponse` foi permanentemente removido. Agora o sistema reporta falhas reais de API, mantendo a transparência total exigida pela diretoria.
    - **MÓDULO DE CONFIGURAÇÕES**: Implementação de interface HTMX para gestão de chaves (Groq/Gemini) em tempo real via banco de dados, eliminando dependência exclusiva de `.env`.

---

### 2. Porta 8080 Bloqueada
- **Sintoma**: "listen tcp :8080: bind: address already in use".
- **Causa**: Processos anteriores do servidor Go não foram encerrados corretamente ao reiniciar o ambiente.
- **Resolução**: Uso sistemático do comando `fuser -k 8080/tcp` antes de cada execução para limpar a porta de rede.

---

### 3. Erro de Sintaxe no Go Template
- **Sintoma**: `template: index.html:26: unexpected "/" in command` (Visualizado no log do navegador).
- **Causa**: Tentativa de usar lógica complexa ou comentários inapropriados dentro das tags `{{ }}` do Go Templates.
- **Resolução**: Simplificação das condicionais no HTML. Garantimos que o `{{if eq .Project "P1"}}` fosse usado de forma limpa e as tags de fechamento corrigidas de `{{/if}}` para `{{end}}` (syntax padrão do Go).

---

### 7. Erro Crítico de Sintaxe no Sidebar (Print do CEO)
- **Sintoma**: `template: index.html:26: unexpected "/" in command`.
- **Causa**: Uso acidental de sintaxe estilo Handlebars/React (`{{/if}}`) em vez da sintaxe nativa do Go Templates (`{{end}}`).
- **Resolução**: Substituição de todos os fechamentos de tag incorretos por `{{end}}` na sidebar de projetos.

### 8. Inconsistência de Layout (Versão Sketch CEO)
- **Sintoma**: A interface original não atendia às especificações visuais do rascunho.
- **Causa**: Layout de 3 colunas padrão era confuso.
- **Resolução**: Reengenharia do `index.html` para um sistema de 2 painéis principais (8/4), navbar superior com navegação de fluxo e integração de badges de status e preview de código em áreas dedicadas conforme o desenho.

### 4. Inconsistência no Banco de Dados (SQLite)
- **Sintoma**: "no such column: project_id" ou "no such column: code".
- **Causa**: O esquema do banco foi atualizado durante as fases do roadmap, mas o arquivo `nexus.db` já existia com a estrutura antiga.
- **Resolução**: 
    - Adicionado comando `ALTER TABLE chat_messages ADD COLUMN ...` no `init()` para migração automática.
    - Implementação de `COALESCE` nas queries para lidar com valores nulos em colunas novas.

---

### 5. Travamento em Requisições HTMX (Infinite Poll)
- **Sintoma**: O chat parava de atualizar ou consumia recursos excessivos.
- **Causa**: Conflito entre o polling de 1s e a latência da API.
- **Resolução**: Otimização do handler `/updates` para ser ultra-leve (puro HTML fragment) e uso de `mu.Lock()` para evitar `race conditions` durante as escritas no log.

---

### 6. Extração Falha de Artefatos
- **Sintoma**: O código era gerado mas não aparecia no preview lateral.
- **Causa**: Blocos de código markdown às vezes não especificavam a linguagem (ex: apenas ` ``` ` em vez de ` ```go `).
- **Resolução**: Ajuste no `addMessage` para aceitar qualquer conteúdo entre crases e forçar a detecção de linguagem baseada no conteúdo inicial (ex: procurar por `package main` ou `<html>`).

---

**Status de Saúde do Sistema**: 🟢 ESTÁVEL
*Última Auditoria: 10/01/2026*
