
CREATE TABLE employees (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(255) NOT NULL,
    cpf VARCHAR(14) UNIQUE NOT NULL,
    role VARCHAR(100),
    department VARCHAR(100),
    salary DECIMAL(10, 2),
    admission_date DATE,
    status BOOLEAN DEFAULT true,
    photo_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Optional: Add some departments for testing the select filter
INSERT INTO employees (full_name, cpf, role, department, salary, admission_date, status) VALUES
('Alice Johnson', '111.111.111-11', 'Desenvolvedora', 'TI', 7500.00, '2023-01-15', true),
('Bob Williams', '222.222.222-22', 'Gerente de Projetos', 'TI', 12000.00, '2022-05-20', true),
('Charlie Brown', '333.333.333-33', 'Analista de Marketing', 'Marketing', 6000.00, '2023-03-10', true),
('Diana Prince', '444.444.444-44', 'Contadora', 'Financeiro', 8000.00, '2022-11-01', false),
('Eve Adams', '555.555.555-55', 'Recursos Humanos', 'RH', 6500.00, '2023-07-01', true),
('Frank White', '666.666.666-66', 'Desenvolvedor', 'TI', 8000.00, '2023-02-28', true),
('Grace Black', '777.777.777-77', 'Analista Financeiro', 'Financeiro', 7000.00, '2022-09-01', true);
