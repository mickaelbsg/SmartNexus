
import { QueryClient } from "@tanstack/react-query";
import { Employee, PaginatedEmployees, DepartmentList, NewEmployeeRequest, UpdateEmployeeRequest } from "@/types/employee";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

// Dummy token for development. In a real app, this would come from a login flow.
let authToken: string | null = null;

export const setAuthToken = (token: string) => {
  authToken = token;
  localStorage.setItem('smartnexus-jwt-token', token);
};

export const getAuthToken = () => {
  if (!authToken && typeof window !== 'undefined') {
    authToken = localStorage.getItem('smartnexus-jwt-token');
  }
  return authToken;
};

export const clearAuthToken = () => {
  authToken = null;
  localStorage.removeItem('smartnexus-jwt-token');
};

const fetcher = async <T>(url: string, method: string = "GET", body?: any): Promise<T> => {
  const token = getAuthToken();
  const headers: HeadersInit = {
    "Content-Type": "application/json",
  };

  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const options: RequestInit = {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  };

  const response = await fetch(url, options);

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({ message: response.statusText }));
    throw new Error(errorData.error || errorData.message || "An unknown error occurred");
  }

  return response.json();
};

export const queryClient = new QueryClient();

// --- Employee API Calls ---

export const fetchEmployees = async (
  page: number,
  pageSize: number,
  departmentFilter?: string,
  statusFilter?: boolean | null
): Promise<PaginatedEmployees> => {
  const params = new URLSearchParams();
  params.append("limit", pageSize.toString());
  params.append("offset", ((page - 1) * pageSize).toString());
  if (departmentFilter) params.append("department", departmentFilter);
  if (statusFilter !== null && statusFilter !== undefined) params.append("status", statusFilter.toString());

  return fetcher<PaginatedEmployees>(`${API_URL}/employees?${params.toString()}`);
};

export const createEmployee = async (employee: NewEmployeeRequest): Promise<Employee> => {
  return fetcher<Employee>(`${API_URL}/employees`, "POST", employee);
};

export const updateEmployee = async (id: string, employee: UpdateEmployeeRequest): Promise<Employee> => {
  return fetcher<Employee>(`${API_URL}/employees/${id}`, "PUT", employee);
};

export const deleteEmployee = async (id: string): Promise<{ message: string }> => {
  return fetcher<{ message: string }>(`${API_URL}/employees/${id}`, "DELETE");
};

export const fetchDepartments = async (): Promise<DepartmentList> => {
  return fetcher<DepartmentList>(`${API_URL}/employees/departments`);
};

// --- Authentication API Call (Dummy for JWT generation) ---
export const login = async (): Promise<{ token: string, message: string }> => {
  const response = await fetcher<{ token: string, message: string }>(`${API_URL}/login`, "POST");
  setAuthToken(response.token);
  return response;
};
