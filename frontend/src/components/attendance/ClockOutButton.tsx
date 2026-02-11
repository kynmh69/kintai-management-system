'use client';

import { useState } from 'react';
import { LogOut } from 'lucide-react';
import { Button } from '@/components/ui';
import { attendanceApi } from '@/lib/api';
import type { Attendance } from '@/types';

// =============================================================================
// Clock-Out Button Component
// =============================================================================

interface ClockOutButtonProps {
  onSuccess?: (attendance: Attendance) => void;
  onError?: (error: string) => void;
  disabled?: boolean;
  className?: string;
}

export function ClockOutButton({
  onSuccess,
  onError,
  disabled = false,
  className,
}: ClockOutButtonProps) {
  const [isLoading, setIsLoading] = useState(false);

  const handleClockOut = async () => {
    setIsLoading(true);
    try {
      const response = await attendanceApi.clockOut();
      onSuccess?.(response.attendance);
    } catch (error) {
      const message = error instanceof Error ? error.message : '退勤処理に失敗しました';
      onError?.(message);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Button
      variant="secondary"
      onClick={handleClockOut}
      disabled={disabled || isLoading}
      isLoading={isLoading}
      leftIcon={!isLoading ? <LogOut className="h-5 w-5" /> : undefined}
      className={className}
      fullWidth
    >
      退勤
    </Button>
  );
}
