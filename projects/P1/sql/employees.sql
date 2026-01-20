```sql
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
```
**Correção do timeout error**

