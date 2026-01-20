
"use client";

import React, { useState } from "react";
import {
  ColumnDef,
  flexRender,
  getCoreRowModel,
  useReactTable,
  getPaginationRowModel,
  SortingState,
  getSortedRowModel,
  ColumnFiltersState,
  getFilteredRowModel,
} from "@tanstack/react-table";
import { format } from "date-fns";
import { ptBR } from "date-fns/locale";
import { ArrowUpDown, Edit, Trash2 } from "lucide-react";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge"; // Assuming you have a Badge component
import { useToast } from "@/components/ui/use-toast";
import { useMutation, useQuery } from "@tanstack/react-query";
import { deleteEmployee, fetchDepartments, fetchEmployees, queryClient } from "@/lib/api";
import { Employee } from "@/types/employee";
import { formatCurrency, formatCPF } from "@/lib/utils";

// Dummy Badge component, assuming Shadcn `badge` was added.
// If not, replace with a simple div with Tailwind classes or add `badge.tsx`.
const Badge: React.FC<React.HTMLAttributes<HTMLDivElement> & { variant?: "default" | "secondary" | "destructive" | "outline" }> = ({ className, variant, ...props }) => (
  <div className={`inline-flex items-center rounded-md border px-2.5 py-0.5 text-xs font-semibold transition-colors focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 ${
    variant === "secondary" ? "border-transparent bg-secondary text-secondary-foreground hover:bg-secondary/80" :
    variant === "destructive" ? "border-transparent bg-destructive text-destructive-foreground hover:bg-destructive/80" :
    variant === "outline" ? "text-foreground" :
    "border-transparent bg-primary text-primary-foreground hover:bg-primary/80"
  } ${className}`} {...props} />
);

interface EmployeeTableProps {
  onEdit: (employee: Employee) => void;
}

export function EmployeeTable({ onEdit }: EmployeeTableProps) {
  const { toast } = useToast();
  const [sorting, setSorting] = useState<SortingState>([]);
  const [columnFilters, setColumnFilters] = useState<ColumnFiltersState>([]);
  const [pagination, setPagination] = useState({
    pageIndex: 0,
    pageSize: 10,
  });
  const [departmentFilter, setDepartmentFilter] = useState<string | undefined>(undefined);
  const [statusFilter, setStatusFilter] = useState<boolean | null>(null); // null means "all"

  const { data: employeeData, isLoading, isError, error } = useQuery({
    queryKey: ["employees", pagination.pageIndex, pagination.pageSize, departmentFilter, statusFilter],
    queryFn: () =>
      fetchEmployees(
        pagination.pageIndex + 1,
        pagination.pageSize,
        departmentFilter,
        statusFilter
      ),
    keepPreviousData: true,
  });

  const { data: departmentsList, isLoading: isLoadingDepartments } = useQuery({
    queryKey: ["departments"],
    queryFn: fetchDepartments,
  });

  const deleteMutation = useMutation({
    mutationFn: deleteEmployee,
    onSuccess: () => {
      toast({
        title: "Sucesso!",
        description: "Funcionário excluído com sucesso.",
        variant: "default",
      });
      queryClient.invalidateQueries({ queryKey: ["employees"] });
    },
    onError: (error: any) => {
      toast({
        title: "Erro ao excluir",
        description: error.message || "Ocorreu um erro ao excluir o funcionário.",
        variant: "destructive",
      });
    },
  });

  const columns: ColumnDef<Employee>[] = [
    {
      accessorKey: "photoUrl",
      header: "Avatar",
      cell: ({ row }) => (
        <Avatar>
          <AvatarImage src={row.getValue("photoUrl")} alt={row.getValue("fullName")} />
          <AvatarFallback>{row.original.fullName.charAt(0).toUpperCase()}</AvatarFallback>
        </Avatar>
      ),
    },
    {
      accessorKey: "fullName",
      header: ({ column }) => {
        return (
          <Button
            variant="ghost"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            Nome Completo
            <ArrowUpDown className="ml-2 h-4 w-4" />
          </Button>
        );
      },
    },
    {
      accessorKey: "cpf",
      header: "CPF",
      cell: ({ row }) => formatCPF(row.original.cpf),
    },
    {
      accessorKey: "department",
      header: "Departamento",
    },
    {
      accessorKey: "role",
      header: "Cargo",
    },
    {
      accessorKey: "salary",
      header: ({ column }) => {
        return (
          <Button
            variant="ghost"
            onClick={() => column.toggleSorting(column.getIsSorted() === "asc")}
          >
            Salário
            <ArrowUpDown className="ml-2 h-4 w-4" />
          </Button>
        );
      },
      cell: ({ row }) => formatCurrency(row.original.salary),
    },
    {
      accessorKey: "admissionDate",
      header: "Admissão",
      cell: ({ row }) => format(new Date(row.original.admissionDate), "dd/MM/yyyy", { locale: ptBR }),
    },
    {
      accessorKey: "status",
      header: "Status",
      cell: ({ row }) => (
        <Badge variant={row.original.status ? "secondary" : "destructive"}>
          {row.original.status ? "Ativo" : "Inativo"}
        </Badge>
      ),
    },
    {
      id: "actions",
      header: "Ações",
      cell: ({ row }) => (
        <div className="flex space-x-2">
          <Button variant="outline" size="icon" onClick={() => onEdit(row.original)}>
            <Edit className="h-4 w-4" />
            <span className="sr-only">Editar</span>
          </Button>
          <Button
            variant="destructive"
            size="icon"
            onClick={() => deleteMutation.mutate(row.original.id)}
            disabled={deleteMutation.isPending}
          >
            {deleteMutation.isPending ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Trash2 className="h-4 w-4" />
            )}
            <span className="sr-only">Excluir</span>
          </Button>
        </div>
      ),
    },
  ];

  const table = useReactTable({
    data: employeeData?.employees || [],
    columns,
    getCoreRowModel: getCoreRowModel(),
    onSortingChange: setSorting,
    getSortedRowModel: getSortedRowModel(),
    onColumnFiltersChange: setColumnFilters,
    getFilteredRowModel: getFilteredRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    onPaginationChange: setPagination,
    state: {
      sorting,
      columnFilters,
      pagination,
    },
    manualPagination: true,
    pageCount: employeeData ? Math.ceil(employeeData.total / pagination.pageSize) : -1,
  });

  if (isLoading) {
    return <div className="text-center py-8">Carregando funcionários...</div>;
  }

  if (isError) {
    return <div className="text-center py-8 text-destructive">Erro ao carregar funcionários: {(error as Error).message}</div>;
  }

  return (
    <div>
      <div className="flex items-center gap-4 py-4">
        <Input
          placeholder="Filtrar por nome..."
          value={(table.getColumn("fullName")?.getFilterValue() as string) ?? ""}
          onChange={(event) =>
            table.getColumn("fullName")?.setFilterValue(event.target.value)
          }
          className="max-w-sm"
        />
        <Select
          value={departmentFilter || ""}
          onValueChange={(value) => setDepartmentFilter(value === "all" ? undefined : value)}
          disabled={isLoadingDepartments}
        >
          <SelectTrigger className="w-[180px]">
            <SelectValue placeholder="Filtrar por departamento" />
          </SelectTrigger>
          <SelectContent>
            {isLoadingDepartments && (
              <SelectItem value="loading" disabled>Carregando...</SelectItem>
            )}
            <SelectItem value="all">Todos os Departamentos</SelectItem>
            {departmentsList?.departments.map((dept) => (
              <SelectItem key={dept} value={dept}>
                {dept}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>

        <Select
          value={statusFilter === null ? "all" : statusFilter ? "true" : "false"}
          onValueChange={(value) =>
            setStatusFilter(value === "all" ? null : value === "true")
          }
        >
          <SelectTrigger className="w-[180px]">
            <SelectValue placeholder="Filtrar por status" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">Todos os Status</SelectItem>
            <SelectItem value="true">Ativo</SelectItem>
            <SelectItem value="false">Inativo</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="rounded-md border bg-card">
        <Table>
          <TableHeader>
            {table.getHeaderGroups().map((headerGroup) => (
              <TableRow key={headerGroup.id}>
                {headerGroup.headers.map((header) => {
                  return (
                    <TableHead key={header.id}>
                      {header.isPlaceholder
                        ? null
                        : flexRender(
                            header.column.columnDef.header,
                            header.getContext()
                          )}
                    </TableHead>
                  );
                })}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {table.getRowModel().rows?.length ? (
              table.getRowModel().rows.map((row) => (
                <TableRow
                  key={row.id}
                  data-state={row.getIsSelected() && "selected"}
                >
                  {row.getVisibleCells().map((cell) => (
                    <TableCell key={cell.id}>
                      {flexRender(cell.column.columnDef.cell, cell.getContext())}
                    </TableCell>
                  ))}
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell colSpan={columns.length} className="h-24 text-center">
                  Nenhum resultado.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>
      <div className="flex items-center justify-end space-x-2 py-4">
        <Button
          variant="outline"
          size="sm"
          onClick={() => table.previousPage()}
          disabled={!table.getCanPreviousPage()}
        >
          Anterior
        </Button>
        <Button
          variant="outline"
          size="sm"
          onClick={() => table.nextPage()}
          disabled={!table.getCanNextPage()}
        >
          Próximo
        </Button>
      </div>
    </div>
  );
}
