
"use client";

import { z } from "zod";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { format } from "date-fns";
import { CalendarIcon, Loader2, UploadCloud } from "lucide-react";
import { ptBR } from "date-fns/locale";
import InputMask from "input-mask-cpf";

import { Button } from "@/components/ui/button";
import {
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { cn } from "@/lib/utils";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Calendar } from "@/components/ui/calendar";
import { useToast } from "@/components/ui/use-toast";
import { createEmployee, updateEmployee, fetchDepartments } from "@/lib/api";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Employee, NewEmployeeRequest, UpdateEmployeeRequest } from "@/types/employee";
import { Separator } from "@/components/ui/separator";

const formSchema = z.object({
  fullName: z.string().min(2, "Nome completo é obrigatório.").max(255),
  cpf: z.string().refine((cpf) => /^\d{3}\.\d{3}\.\d{3}-\d{2}$/.test(cpf), "CPF inválido."),
  role: z.string().min(1, "Cargo é obrigatório.").max(100),
  department: z.string().min(1, "Departamento é obrigatório.").max(100),
  salary: z.coerce.number().min(0, "Salário deve ser positivo.").max(999999.99),
  admissionDate: z.date({
    required_error: "Data de admissão é obrigatória.",
  }),
  photoUrl: z.string().optional(),
});

interface EmployeeFormProps {
  onClose: () => void;
  employeeToEdit?: Employee | null;
}

export function EmployeeForm({ onClose, employeeToEdit }: EmployeeFormProps) {
  const { toast } = useToast();

  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      fullName: employeeToEdit?.fullName || "",
      cpf: employeeToEdit?.cpf || "",
      role: employeeToEdit?.role || "",
      department: employeeToEdit?.department || "",
      salary: employeeToEdit?.salary || 0,
      admissionDate: employeeToEdit?.admissionDate ? new Date(employeeToEdit.admissionDate) : undefined,
      photoUrl: employeeToEdit?.photoUrl || "",
    },
  });

  const { data: departments, isLoading: isLoadingDepartments } = useQuery({
    queryKey: ["departments"],
    queryFn: fetchDepartments,
  });

  const createMutation = useMutation({
    mutationFn: createEmployee,
    onSuccess: () => {
      toast({
        title: "Sucesso!",
        description: "Funcionário cadastrado com sucesso.",
        variant: "default",
      });
      onClose();
    },
    onError: (error: any) => {
      toast({
        title: "Erro ao cadastrar",
        description: error.message || "Ocorreu um erro ao cadastrar o funcionário.",
        variant: "destructive",
      });
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateEmployeeRequest }) =>
      updateEmployee(id, data),
    onSuccess: () => {
      toast({
        title: "Sucesso!",
        description: "Funcionário atualizado com sucesso.",
        variant: "default",
      });
      onClose();
    },
    onError: (error: any) => {
      toast({
        title: "Erro ao atualizar",
        description: error.message || "Ocorreu um erro ao atualizar o funcionário.",
        variant: "destructive",
      });
    },
  });

  async function onSubmit(values: z.infer<typeof formSchema>) {
    if (employeeToEdit) {
      // Update existing employee
      const updateData: UpdateEmployeeRequest = {
        fullName: values.fullName,
        cpf: values.cpf,
        role: values.role,
        department: values.department,
        salary: values.salary,
        admissionDate: values.admissionDate.toISOString(),
        photoUrl: values.photoUrl,
      };
      updateMutation.mutate({ id: employeeToEdit.id, data: updateData });
    } else {
      // Create new employee
      const newEmployeeData: NewEmployeeRequest = {
        fullName: values.fullName,
        cpf: values.cpf,
        role: values.role,
        department: values.department,
        salary: values.salary,
        admissionDate: values.admissionDate.toISOString(),
        photoUrl: values.photoUrl || "",
      };
      createMutation.mutate(newEmployeeData);
    }
  }

  const isLoading = createMutation.isPending || updateMutation.isPending;

  const handleCPFInput = (event: React.ChangeEvent<HTMLInputElement>) => {
    const input = event.target;
    InputMask.apply(input, { format: "000.000.000-00" });
    form.setValue("cpf", input.value, { shouldValidate: true });
  };

  const handleSalaryInput = (event: React.ChangeEvent<HTMLInputElement>) => {
    let value = event.target.value;
    // Remove R$, spaces, and commas
    value = value.replace(/[R$\s.,]/g, '');
    // Convert to number, then back to currency format
    const numericValue = parseFloat(value) / 100; // Assuming input is always in cents
    if (!isNaN(numericValue)) {
      form.setValue("salary", numericValue, { shouldValidate: true });
    } else {
      form.setValue("salary", 0, { shouldValidate: true });
    }
  };

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
        <DialogHeader>
          <DialogTitle>{employeeToEdit ? "Editar Funcionário" : "Cadastrar Novo Funcionário"}</DialogTitle>
          <DialogDescription>
            Preencha os dados do funcionário para {employeeToEdit ? "atualizar" : "cadastrar"} no sistema.
          </DialogDescription>
        </DialogHeader>

        <Separator />

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <FormField
            control={form.control}
            name="fullName"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Nome Completo</FormLabel>
                <FormControl>
                  <Input placeholder="John Doe" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="cpf"
            render={({ field }) => (
              <FormItem>
                <FormLabel>CPF</FormLabel>
                <FormControl>
                  <Input
                    placeholder="000.000.000-00"
                    {...field}
                    onChange={handleCPFInput}
                    onBlur={(e) => {
                      InputMask.remove(e.target); // Remove mask on blur for better validation if needed
                      field.onBlur();
                    }}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="role"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Cargo</FormLabel>
                <FormControl>
                  <Input placeholder="Desenvolvedor Sênior" {...field} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="department"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Departamento</FormLabel>
                <Select
                  onValueChange={field.onChange}
                  defaultValue={field.value}
                  value={field.value}
                  disabled={isLoadingDepartments}
                >
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue placeholder="Selecione um departamento" />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {isLoadingDepartments && (
                      <SelectItem value="loading" disabled>Carregando...</SelectItem>
                    )}
                    {departments?.departments.map((dept) => (
                      <SelectItem key={dept} value={dept}>
                        {dept}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="salary"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Salário</FormLabel>
                <FormControl>
                  <div className="relative">
                    <span className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground">R$</span>
                    <Input
                      type="text"
                      placeholder="0.00"
                      className="pl-9"
                      {...field}
                      value={field.value.toFixed(2).replace('.', ',')} // Display formatted value
                      onChange={handleSalaryInput}
                      onFocus={(e) => e.target.select()} // Select all on focus for easy editing
                      onBlur={(e) => {
                        // Re-format on blur to ensure 2 decimal places
                        const val = parseFloat(e.target.value.replace('R$', '').replace(/\./g, '').replace(',', '.'));
                        if (!isNaN(val)) {
                          field.onChange(val);
                        } else {
                          field.onChange(0);
                        }
                      }}
                    />
                  </div>
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="admissionDate"
            render={({ field }) => (
              <FormItem className="flex flex-col">
                <FormLabel>Data de Admissão</FormLabel>
                <Popover>
                  <PopoverTrigger asChild>
                    <FormControl>
                      <Button
                        variant={"outline"}
                        className={cn(
                          "w-full pl-3 text-left font-normal",
                          !field.value && "text-muted-foreground"
                        )}
                      >
                        {field.value ? (
                          format(field.value, "PPP", { locale: ptBR })
                        ) : (
                          <span>Selecione uma data</span>
                        )}
                        <CalendarIcon className="ml-auto h-4 w-4 opacity-50" />
                      </Button>
                    </FormControl>
                  </PopoverTrigger>
                  <PopoverContent className="w-auto p-0" align="start">
                    <Calendar
                      mode="single"
                      selected={field.value}
                      onSelect={field.onChange}
                      disabled={(date) => date > new Date() || date < new Date("1900-01-01")}
                      initialFocus
                      locale={ptBR}
                    />
                  </PopoverContent>
                </Popover>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name="photoUrl"
            render={({ field }) => (
              <FormItem className="md:col-span-2">
                <FormLabel>Avatar (URL)</FormLabel>
                <FormControl>
                  <div className="flex items-center space-x-2">
                    <Input
                      placeholder="https://exemplo.com/avatar.jpg"
                      {...field}
                      value={field.value || ""}
                    />
                    <Button type="button" variant="outline" size="icon" className="shrink-0">
                      <UploadCloud className="h-4 w-4" />
                      <span className="sr-only">Upload imagem</span>
                    </Button>
                  </div>
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={onClose} disabled={isLoading}>
            Cancelar
          </Button>
          <Button type="submit" disabled={isLoading}>
            {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            {employeeToEdit ? "Salvar Alterações" : "Cadastrar"}
          </Button>
        </DialogFooter>
      </form>
    </Form>
  );
}
