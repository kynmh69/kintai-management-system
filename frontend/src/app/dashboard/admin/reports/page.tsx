'use client';

import { useState, useCallback, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { Users, Calendar, Clock, TrendingUp } from 'lucide-react';
import { useAuth } from '@/lib/auth';
import { MonthPicker } from '@/components/ui/MonthPicker';
import { EmployeeReportTable } from '@/components/admin';
import type { AttendanceReportResponse } from '@/types';

// =============================================================================
// Admin Reports Page
// =============================================================================

export const dynamic = 'force-dynamic';

function getMonthRange(date: Date): { start: string; end: string } {
  const year = date.getFullYear();
  const month = date.getMonth();

  const start = new Date(year, month, 1);
  const end = new Date(year, month + 1, 0);

  const formatDate = (d: Date) => {
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
  };

  return {
    start: formatDate(start),
    end: formatDate(end),
  };
}

function formatHours(hours: number): string {
  const h = Math.floor(hours);
  const m = Math.round((hours - h) * 60);
  return `${h}時間${m}分`;
}

export default function AdminReportsPage() {
  const router = useRouter();
  const { user, isLoading: authLoading } = useAuth();
  const [currentMonth, setCurrentMonth] = useState(new Date());
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [report, setReport] = useState<AttendanceReportResponse | null>(null);

  const fetchReport = useCallback(async (month: Date) => {
    setIsLoading(true);
    setError(null);

    const { start, end } = getMonthRange(month);

    try {
      const response = await fetch(`/api/v1/admin/reports?start_date=${start}&end_date=${end}`, {
        credentials: 'include',
      });

      if (!response.ok) {
        throw new Error('レポートの取得に失敗しました');
      }

      const data: AttendanceReportResponse = await response.json();
      setReport(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'エラーが発生しました');
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/login');
      return;
    }

    if (!authLoading && user && user.role !== 'admin') {
      router.push('/dashboard');
      return;
    }

    if (!authLoading && user && user.role === 'admin') {
      fetchReport(currentMonth);
    }
  }, [authLoading, user, router, currentMonth, fetchReport]);

  const handleMonthChange = (newMonth: Date) => {
    setCurrentMonth(newMonth);
  };

  // Calculate summary statistics
  const stats = report
    ? {
        totalEmployees: report.summaries.length,
        totalDays: report.summaries.reduce((sum, s) => sum + s.total_days, 0),
        totalHours: report.summaries.reduce((sum, s) => sum + s.total_hours, 0),
        avgHoursPerEmployee:
          report.summaries.length > 0
            ? report.summaries.reduce((sum, s) => sum + s.total_hours, 0) / report.summaries.length
            : 0,
      }
    : { totalEmployees: 0, totalDays: 0, totalHours: 0, avgHoursPerEmployee: 0 };

  if (authLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-primary-600" />
      </div>
    );
  }

  if (!user || user.role !== 'admin') {
    return null;
  }

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="mb-8">
          <h1 className="text-2xl font-bold text-gray-900">勤怠レポート</h1>
          <p className="mt-1 text-sm text-gray-600">従業員の勤怠状況を月別で確認できます</p>
        </div>

        {/* Month Picker */}
        <div className="mb-6">
          <MonthPicker value={currentMonth} onChange={handleMonthChange} />
        </div>

        {/* Error Display */}
        {error && (
          <div className="mb-6 p-4 bg-red-50 border border-red-200 rounded-lg">
            <p className="text-sm text-red-600">{error}</p>
          </div>
        )}

        {/* Summary Cards */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-8">
          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center gap-3">
              <div className="flex-shrink-0 h-10 w-10 bg-blue-100 rounded-lg flex items-center justify-center">
                <Users className="h-5 w-5 text-blue-600" />
              </div>
              <div>
                <p className="text-sm text-gray-500">対象従業員数</p>
                <p className="text-xl font-bold text-gray-900">
                  {isLoading ? '--' : stats.totalEmployees}
                  <span className="text-sm font-normal text-gray-500 ml-1">名</span>
                </p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center gap-3">
              <div className="flex-shrink-0 h-10 w-10 bg-green-100 rounded-lg flex items-center justify-center">
                <Calendar className="h-5 w-5 text-green-600" />
              </div>
              <div>
                <p className="text-sm text-gray-500">総出勤日数</p>
                <p className="text-xl font-bold text-gray-900">
                  {isLoading ? '--' : stats.totalDays}
                  <span className="text-sm font-normal text-gray-500 ml-1">日</span>
                </p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center gap-3">
              <div className="flex-shrink-0 h-10 w-10 bg-purple-100 rounded-lg flex items-center justify-center">
                <Clock className="h-5 w-5 text-purple-600" />
              </div>
              <div>
                <p className="text-sm text-gray-500">総勤務時間</p>
                <p className="text-xl font-bold text-gray-900">
                  {isLoading ? '--' : formatHours(stats.totalHours)}
                </p>
              </div>
            </div>
          </div>

          <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
            <div className="flex items-center gap-3">
              <div className="flex-shrink-0 h-10 w-10 bg-orange-100 rounded-lg flex items-center justify-center">
                <TrendingUp className="h-5 w-5 text-orange-600" />
              </div>
              <div>
                <p className="text-sm text-gray-500">平均勤務時間/人</p>
                <p className="text-xl font-bold text-gray-900">
                  {isLoading ? '--' : formatHours(stats.avgHoursPerEmployee)}
                </p>
              </div>
            </div>
          </div>
        </div>

        {/* Period Info */}
        {report && (
          <div className="mb-4 text-sm text-gray-500">
            対象期間: {report.period.start_date} 〜 {report.period.end_date}
          </div>
        )}

        {/* Employee Report Table */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
          <div className="px-6 py-4 border-b border-gray-200">
            <h2 className="text-lg font-semibold text-gray-900">従業員別勤怠サマリー</h2>
          </div>
          <EmployeeReportTable summaries={report?.summaries ?? []} isLoading={isLoading} />
        </div>
      </div>
    </div>
  );
}
