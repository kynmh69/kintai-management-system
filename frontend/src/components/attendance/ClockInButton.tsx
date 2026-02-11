'use client';

import { useState } from 'react';
import { LogIn } from 'lucide-react';
import { Button } from '@/components/ui';
import { attendanceApi } from '@/lib/api';
import type { Attendance } from '@/types';

// =============================================================================
// Clock-In Button Component
// =============================================================================

interface ClockInButtonProps {
  onSuccess?: (attendance: Attendance) => void;
  onError?: (error: string) => void;
  disabled?: boolean;
  className?: string;
}

export function ClockInButton({
  onSuccess,
  onError,
  disabled = false,
  className,
}: ClockInButtonProps) {
  const [isLoading, setIsLoading] = useState(false);

  const handleClockIn = async () => {
    setIsLoading(true);
    try {
      const response = await attendanceApi.clockIn();
      onSuccess?.(response.attendance);
    } catch (error) {
      const message = error instanceof Error ? error.message : '出勤処理に失敗しました';
      onError?.(message);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Button
      onClick={handleClockIn}
      disabled={disabled || isLoading}
      isLoading={isLoading}
      leftIcon={!isLoading ? <LogIn className="h-5 w-5" /> : undefined}
      className={className}
      fullWidth
    >
      出勤
    </Button>
  );
}
