
"use client";

import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogTrigger } from "@/components/ui/dialog";
import { EmployeeForm } from "./employee-form";
import { EmployeeTable } from "./employee-table";
import { useToast } from "@/components/ui/use-toast";
import { login, getAuthToken } from "@/lib/api";
import { Employee } from "@/types/employee";
import { PlusCircle } from "lucide-react";

export default function Dashboard() {
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingEmployee, setEditingEmployee] = useState<Employee | null>(null);
  const { toast } = useToast();
  const queryClient = useQueryClient();

  useEffect(() => {
    const setupAuth = async () => {
      let token = getAuthToken();
      if (!token) {
        try {
          const res = await login();
          toast({
            title: "Autenticação bem-sucedida",
            description: res.message,
            variant: "default",
          });
        } catch (error: any) {
          toast({
            title: "Erro de Autenticação",
            description: `Não foi possível obter token JWT: ${error.message}`,
            variant: "destructive",
          });
        }
      }
    };
    setupAuth();
  }, [toast]);

  const handleEdit = (employee: Employee) => {
    setEditingEmployee(employee);
    setIsFormOpen(true);
  };

  const handleFormClose = () => {
    setIsFormOpen(false);
    setEditingEmployee(null); // Clear editing employee on close
    queryClient.invalidateQueries({ queryKey: ['employees'] });
    queryClient.invalidateQueries({ queryKey: ['departments'] });
  };

  return (
    <div className="w-full max-w-7xl mx-auto py-8">
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-3xl font-semibold text-foreground">Lista de Funcionários</h2>
        <Dialog open={isFormOpen} onOpenChange={setIsFormOpen}>
          <DialogTrigger asChild>
            <Button onClick={() => setEditingEmployee(null)} className="flex items-center gap-2">
              <PlusCircle className="h-5 w-5" /> Cadastrar Funcionário
            </Button>
          </DialogTrigger>
          <DialogContent className="sm:max-w-[700px]">
            <EmployeeForm onClose={handleFormClose} employeeToEdit={editingEmployee} />
          </DialogContent>
        </Dialog>
      </div>
      <EmployeeTable onEdit={handleEdit} />
    </div>
  );
}
