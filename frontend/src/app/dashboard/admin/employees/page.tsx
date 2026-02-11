'use client';

import { useState, useEffect, useCallback } from 'react';
import { Card, CardHeader, CardContent } from '@/components/ui';
import { EmployeeForm, EmployeeList } from '@/components/admin';
import { adminApi } from '@/lib/api';
import { useAuth } from '@/lib/auth';
import { useRouter } from 'next/navigation';
import type { User, Employee } from '@/types';
import { Users, Plus, X } from 'lucide-react';
import { Button } from '@/components/ui';

// =============================================================================
// Admin Employees Page
// =============================================================================

export const dynamic = 'force-dynamic';

export default function AdminEmployeesPage() {
  const { user } = useAuth();
  const router = useRouter();
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [totalEmployees, setTotalEmployees] = useState(0);

  // Redirect if not admin
  useEffect(() => {
    if (user && user.role !== 'admin') {
      router.push('/dashboard');
    }
  }, [user, router]);

  const fetchEmployees = useCallback(async () => {
    try {
      setIsLoading(true);
      const response = await adminApi.listEmployees(1, 100);
      setEmployees(response.employees);
      setTotalEmployees(response.total);
    } catch (err) {
      console.error('Failed to fetch employees:', err);
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchEmployees();
  }, [fetchEmployees]);

  const handleEmployeeCreated = (newEmployee: User) => {
    // Convert User to Employee (they share the same fields we need)
    const employee: Employee = {
      id: newEmployee.id,
      email: newEmployee.email,
      name: newEmployee.name,
      role: newEmployee.role,
      created_at: newEmployee.created_at,
    };
    setEmployees((prev) => [employee, ...prev]);
    setTotalEmployees((prev) => prev + 1);
    setShowForm(false);
  };

  if (user?.role !== 'admin') {
    return null;
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">従業員管理</h1>
          <p className="text-gray-500 mt-1">従業員アカウントの登録・管理</p>
        </div>
        <Button
          onClick={() => setShowForm(!showForm)}
          leftIcon={showForm ? <X className="h-5 w-5" /> : <Plus className="h-5 w-5" />}
          variant={showForm ? 'secondary' : 'primary'}
        >
          {showForm ? '閉じる' : '新規登録'}
        </Button>
      </div>

      {/* New Employee Form */}
      {showForm && (
        <EmployeeForm onSuccess={handleEmployeeCreated} onCancel={() => setShowForm(false)} />
      )}

      {/* Employee List */}
      <Card>
        <CardHeader
          title="従業員一覧"
          description={`${totalEmployees}名の従業員`}
          action={<Users className="h-6 w-6 text-gray-400" />}
        />
        <CardContent className="p-0">
          <EmployeeList employees={employees} isLoading={isLoading} />
        </CardContent>
      </Card>
    </div>
  );
}
