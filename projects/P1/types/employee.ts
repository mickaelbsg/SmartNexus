export interface Employee {
  id: string;
  full_name: string;
  cpf: string;
  role: string;
  department: string;
  salary: number;
  admission_date: string; // Ou Date, dependendo de como você formata na tabela
  status: boolean;
  photo_url: string;
  created_at: string;
}

export interface Department {
  id: string;
  name: string;
}
