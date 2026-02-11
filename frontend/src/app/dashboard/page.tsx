'use client';

import { useState, useEffect, useCallback } from 'react';
import { useAuth } from '@/lib/auth';
import { Card, CardHeader, CardContent } from '@/components/ui';
import { ClockInButton, ClockOutButton, AttendanceStatus } from '@/components/attendance';
import { attendanceApi } from '@/lib/api';
import { Clock, AlertCircle } from 'lucide-react';
import type { Attendance, AttendanceStatus as Status } from '@/types';

// =============================================================================
// Dashboard Page
// =============================================================================

export const dynamic = 'force-dynamic';

export default function DashboardPage() {
  const { user } = useAuth();
  const [status, setStatus] = useState<Status>('NOT_WORKING');
  const [attendance, setAttendance] = useState<Attendance | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  // Current date/time display
  const now = new Date();
  const dateString = now.toLocaleDateString('ja-JP', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  });

  // Current time (updates on reload)
  const [currentTime, setCurrentTime] = useState(
    now.toLocaleTimeString('ja-JP', { hour: '2-digit', minute: '2-digit' })
  );

  // Update time every minute
  useEffect(() => {
    const interval = setInterval(() => {
      setCurrentTime(
        new Date().toLocaleTimeString('ja-JP', { hour: '2-digit', minute: '2-digit' })
      );
    }, 60000);
    return () => clearInterval(interval);
  }, []);

  // Fetch today's attendance status
  const fetchTodayStatus = useCallback(async () => {
    try {
      setIsLoading(true);
      setError(null);
      const data = await attendanceApi.getToday();
      setStatus(data.status);
      setAttendance(data.attendance ?? null);
    } catch (err) {
      console.error('Failed to fetch attendance status:', err);
      setError('勤怠状態の取得に失敗しました');
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchTodayStatus();
  }, [fetchTodayStatus]);

  // Handle successful clock-in
  const handleClockInSuccess = (newAttendance: Attendance) => {
    setStatus('WORKING');
    setAttendance(newAttendance);
    setError(null);
  };

  // Handle successful clock-out
  const handleClockOutSuccess = (updatedAttendance: Attendance) => {
    setStatus('FINISHED');
    setAttendance(updatedAttendance);
    setError(null);
  };

  // Handle errors
  const handleError = (errorMessage: string) => {
    setError(errorMessage);
    // Clear error after 5 seconds
    setTimeout(() => setError(null), 5000);
  };

  // Determine button states based on status
  const canClockIn = status === 'NOT_WORKING' || status === 'FINISHED';
  const canClockOut = status === 'WORKING';

  return (
    <div className="space-y-6">
      {/* Welcome Section */}
      <div>
        <h1 className="text-2xl font-bold text-gray-900">ようこそ、{user?.name}さん</h1>
        <p className="text-gray-500 mt-1">{dateString}</p>
      </div>

      {/* Error Message */}
      {error && (
        <div className="flex items-center gap-2 p-4 bg-red-50 border border-red-200 rounded-lg text-red-700">
          <AlertCircle className="h-5 w-5 flex-shrink-0" />
          <span>{error}</span>
        </div>
      )}

      {/* Attendance Card */}
      <Card variant="elevated" className="max-w-md">
        <CardHeader
          title="本日の勤怠"
          description="出勤・退勤の打刻を行えます"
          action={
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900">
              <Clock className="h-6 w-6 text-primary-600" />
              {currentTime}
            </div>
          }
        />
        <CardContent>
          {isLoading ? (
            <div className="flex items-center justify-center py-8">
              <div className="animate-spin rounded-full h-8 w-8 border-t-2 border-b-2 border-primary-600" />
            </div>
          ) : (
            <div className="space-y-6">
              {/* Status Display */}
              <AttendanceStatus status={status} attendance={attendance} />

              {/* Action Buttons */}
              <div className="flex gap-3">
                <ClockInButton
                  onSuccess={handleClockInSuccess}
                  onError={handleError}
                  disabled={!canClockIn}
                />
                <ClockOutButton
                  onSuccess={handleClockOutSuccess}
                  onError={handleError}
                  disabled={!canClockOut}
                />
              </div>

              {/* Re-clock-in hint */}
              {status === 'FINISHED' && (
                <p className="text-xs text-gray-500 text-center">※ 退勤後も再出勤が可能です</p>
              )}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
