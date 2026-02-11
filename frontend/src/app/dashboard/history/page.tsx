'use client';

import { useState, useEffect, useCallback } from 'react';
import { Card, CardHeader, CardContent, MonthPicker } from '@/components/ui';
import { AttendanceTable } from '@/components/attendance';
import { attendanceApi } from '@/lib/api';
import type { Attendance } from '@/types';

// =============================================================================
// History Page
// =============================================================================

export const dynamic = 'force-dynamic';

export default function HistoryPage() {
  const [selectedMonth, setSelectedMonth] = useState(() => {
    const now = new Date();
    return new Date(now.getFullYear(), now.getMonth(), 1);
  });
  const [attendances, setAttendances] = useState<Attendance[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [totalRecords, setTotalRecords] = useState(0);

  const fetchHistory = useCallback(async () => {
    try {
      setIsLoading(true);
      setError(null);

      // Calculate start and end dates for the selected month
      const startDate = new Date(selectedMonth.getFullYear(), selectedMonth.getMonth(), 1);
      const endDate = new Date(selectedMonth.getFullYear(), selectedMonth.getMonth() + 1, 0);

      const response = await attendanceApi.getHistory({
        start_date: startDate.toISOString().split('T')[0],
        end_date: endDate.toISOString().split('T')[0],
        limit: 100,
      });

      setAttendances(response.attendances);
      setTotalRecords(response.total);
    } catch (err) {
      console.error('Failed to fetch history:', err);
      setError('履歴の取得に失敗しました');
    } finally {
      setIsLoading(false);
    }
  }, [selectedMonth]);

  useEffect(() => {
    fetchHistory();
  }, [fetchHistory]);

  // Calculate summary statistics
  const totalDays = attendances.length;
  const totalWorkMinutes = attendances.reduce((sum, a) => {
    if (a.clock_out_at) {
      const start = new Date(a.clock_in_at);
      const end = new Date(a.clock_out_at);
      return sum + (end.getTime() - start.getTime()) / (1000 * 60);
    }
    return sum;
  }, 0);
  const totalWorkHours = Math.floor(totalWorkMinutes / 60);
  const remainingMinutes = Math.floor(totalWorkMinutes % 60);
  const avgMinutesPerDay = totalDays > 0 ? Math.floor(totalWorkMinutes / totalDays) : 0;
  const avgHours = Math.floor(avgMinutesPerDay / 60);
  const avgMins = avgMinutesPerDay % 60;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">勤怠履歴</h1>
          <p className="text-gray-500 mt-1">月別の勤怠記録を確認できます</p>
        </div>
        <MonthPicker value={selectedMonth} onChange={setSelectedMonth} />
      </div>

      {/* Summary Cards */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <Card>
          <CardContent className="text-center py-4">
            <p className="text-sm text-gray-500">出勤日数</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">{totalDays} 日</p>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="text-center py-4">
            <p className="text-sm text-gray-500">総勤務時間</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">
              {totalWorkHours}時間{remainingMinutes}分
            </p>
          </CardContent>
        </Card>
        <Card>
          <CardContent className="text-center py-4">
            <p className="text-sm text-gray-500">平均勤務時間/日</p>
            <p className="text-2xl font-bold text-gray-900 mt-1">
              {avgHours}時間{avgMins}分
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Error Display */}
      {error && (
        <div className="p-4 bg-red-50 border border-red-200 rounded-lg text-red-700">{error}</div>
      )}

      {/* Attendance Table */}
      <Card>
        <CardHeader title="勤怠一覧" description={`${totalRecords}件の記録`} />
        <CardContent className="p-0">
          <AttendanceTable attendances={attendances} isLoading={isLoading} />
        </CardContent>
      </Card>
    </div>
  );
}
