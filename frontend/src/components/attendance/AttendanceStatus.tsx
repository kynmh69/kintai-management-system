'use client';

import { Clock, CheckCircle, XCircle } from 'lucide-react';
import type { Attendance, AttendanceStatus as Status } from '@/types';

// =============================================================================
// Attendance Status Component
// =============================================================================

interface AttendanceStatusProps {
  status: Status;
  attendance?: Attendance | null;
  className?: string;
}

const statusConfig: Record<
  Status,
  {
    label: string;
    icon: typeof Clock;
    bgColor: string;
    textColor: string;
    iconColor: string;
  }
> = {
  NOT_WORKING: {
    label: '未出勤',
    icon: XCircle,
    bgColor: 'bg-gray-100',
    textColor: 'text-gray-700',
    iconColor: 'text-gray-500',
  },
  WORKING: {
    label: '勤務中',
    icon: Clock,
    bgColor: 'bg-green-100',
    textColor: 'text-green-700',
    iconColor: 'text-green-500',
  },
  FINISHED: {
    label: '退勤済み',
    icon: CheckCircle,
    bgColor: 'bg-blue-100',
    textColor: 'text-blue-700',
    iconColor: 'text-blue-500',
  },
};

function formatTime(dateString?: string): string {
  if (!dateString) return '--:--';
  const date = new Date(dateString);
  return date.toLocaleTimeString('ja-JP', {
    hour: '2-digit',
    minute: '2-digit',
  });
}

function formatDuration(minutes: number): string {
  const hours = Math.floor(minutes / 60);
  const mins = minutes % 60;
  return `${hours}時間${mins}分`;
}

function calculateWorkDuration(clockIn: string, clockOut?: string | null): number {
  const start = new Date(clockIn);
  const end = clockOut ? new Date(clockOut) : new Date();
  return Math.floor((end.getTime() - start.getTime()) / (1000 * 60));
}

export function AttendanceStatus({ status, attendance, className = '' }: AttendanceStatusProps) {
  const config = statusConfig[status];
  const Icon = config.icon;

  const clockInTime = attendance?.clock_in_at;
  const clockOutTime = attendance?.clock_out_at;
  const workDuration =
    status !== 'NOT_WORKING' && clockInTime
      ? calculateWorkDuration(clockInTime, clockOutTime)
      : null;

  return (
    <div className={`space-y-4 ${className}`}>
      {/* Status Badge */}
      <div
        className={`inline-flex items-center gap-2 px-4 py-2 rounded-full ${config.bgColor} ${config.textColor}`}
      >
        <Icon className={`h-5 w-5 ${config.iconColor}`} />
        <span className="font-semibold">{config.label}</span>
      </div>

      {/* Time Details */}
      <div className="grid grid-cols-3 gap-4 text-center">
        <div>
          <p className="text-sm text-gray-500">出勤時刻</p>
          <p className="text-lg font-semibold text-gray-900">{formatTime(clockInTime)}</p>
        </div>
        <div>
          <p className="text-sm text-gray-500">退勤時刻</p>
          <p className="text-lg font-semibold text-gray-900">
            {formatTime(clockOutTime ?? undefined)}
          </p>
        </div>
        <div>
          <p className="text-sm text-gray-500">勤務時間</p>
          <p className="text-lg font-semibold text-gray-900">
            {workDuration !== null ? formatDuration(workDuration) : '--'}
          </p>
        </div>
      </div>
    </div>
  );
}
