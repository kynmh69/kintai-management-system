'use client';

import { useEffect, type ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useAuth } from '@/lib/auth';
import { Clock, History, Users, BarChart3, LogOut, User } from 'lucide-react';
import { Button } from '@/components/ui';

// =============================================================================
// Dashboard Layout
// =============================================================================

interface DashboardLayoutProps {
  children: ReactNode;
}

export default function DashboardLayout({ children }: DashboardLayoutProps) {
  const { user, isLoading, isAuthenticated, logout } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!isLoading && !isAuthenticated) {
      router.push('/');
    }
  }, [isLoading, isAuthenticated, router]);

  if (isLoading) {
    return (
      <div className="flex items-center justify-center min-h-screen bg-gray-50">
        <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-primary-600" />
      </div>
    );
  }

  if (!isAuthenticated || !user) {
    return null;
  }

  const isAdmin = user.role === 'admin';

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            {/* Logo */}
            <Link href="/dashboard" className="flex items-center gap-2">
              <Clock className="h-8 w-8 text-primary-600" />
              <span className="text-xl font-bold text-gray-900">勤怠管理</span>
            </Link>

            {/* Navigation */}
            <nav className="hidden md:flex items-center gap-6">
              <Link
                href="/dashboard"
                className="text-gray-600 hover:text-primary-600 font-medium transition-colors"
              >
                ダッシュボード
              </Link>
              <Link
                href="/dashboard/history"
                className="text-gray-600 hover:text-primary-600 font-medium transition-colors"
              >
                勤怠履歴
              </Link>
              {isAdmin && (
                <>
                  <Link
                    href="/dashboard/admin/employees"
                    className="text-gray-600 hover:text-primary-600 font-medium transition-colors"
                  >
                    従業員管理
                  </Link>
                  <Link
                    href="/dashboard/admin/reports"
                    className="text-gray-600 hover:text-primary-600 font-medium transition-colors"
                  >
                    レポート
                  </Link>
                </>
              )}
            </nav>

            {/* User Menu */}
            <div className="flex items-center gap-4">
              <div className="flex items-center gap-2 text-sm text-gray-600">
                <User className="h-5 w-5" />
                <span>{user.name}</span>
                {isAdmin && (
                  <span className="px-2 py-0.5 text-xs font-medium bg-primary-100 text-primary-700 rounded-full">
                    管理者
                  </span>
                )}
              </div>
              <Button
                variant="ghost"
                size="sm"
                onClick={logout}
                leftIcon={<LogOut className="h-4 w-4" />}
              >
                ログアウト
              </Button>
            </div>
          </div>
        </div>
      </header>

      {/* Mobile Navigation */}
      <nav className="md:hidden bg-white border-b border-gray-200 px-4 py-2">
        <div className="flex items-center gap-4 overflow-x-auto">
          <Link
            href="/dashboard"
            className="flex items-center gap-1 text-sm text-gray-600 hover:text-primary-600 whitespace-nowrap"
          >
            <Clock className="h-4 w-4" />
            ダッシュボード
          </Link>
          <Link
            href="/dashboard/history"
            className="flex items-center gap-1 text-sm text-gray-600 hover:text-primary-600 whitespace-nowrap"
          >
            <History className="h-4 w-4" />
            履歴
          </Link>
          {isAdmin && (
            <>
              <Link
                href="/dashboard/admin/employees"
                className="flex items-center gap-1 text-sm text-gray-600 hover:text-primary-600 whitespace-nowrap"
              >
                <Users className="h-4 w-4" />
                従業員
              </Link>
              <Link
                href="/dashboard/admin/reports"
                className="flex items-center gap-1 text-sm text-gray-600 hover:text-primary-600 whitespace-nowrap"
              >
                <BarChart3 className="h-4 w-4" />
                レポート
              </Link>
            </>
          )}
        </div>
      </nav>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">{children}</main>
    </div>
  );
}
