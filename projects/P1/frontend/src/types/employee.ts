
export interface Employee {
  id: string;
  fullName: string;
  cpf: string;
  role: string;
  department: string;
  salary: number;
  admissionDate: string; // ISO 8601 string
  status: boolean;
  photoUrl: string;
  createdAt: string; // ISO 8601 string
}

export interface NewEmployeeRequest {
  fullName: string;
  cpf: string;
  role: string;
  department: string;
  salary: number;
  admissionDate: string; // ISO 8601 string
  photoUrl: string;
}

export interface UpdateEmployeeRequest {
  fullName?: string;
  cpf?: string;
  role?: string;
  department?: string;
  salary?: number;
  admissionDate?: string; // ISO 8601 string
  status?: boolean;
  photoUrl?: string;
}

export interface PaginatedEmployees {
  employees: Employee[];
  total: number;
  limit: number;
  offset: number;
}

export interface DepartmentList {
  departments: string[];
}
