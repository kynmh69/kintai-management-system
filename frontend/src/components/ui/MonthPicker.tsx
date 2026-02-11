'use client';

import { ChevronLeft, ChevronRight, Calendar } from 'lucide-react';
import { Button } from '@/components/ui';

// =============================================================================
// Month Picker Component
// =============================================================================

interface MonthPickerProps {
  value: Date;
  onChange: (date: Date) => void;
  className?: string;
}

export function MonthPicker({ value, onChange, className = '' }: MonthPickerProps) {
  const formatMonth = (date: Date) => {
    return date.toLocaleDateString('ja-JP', {
      year: 'numeric',
      month: 'long',
    });
  };

  const goToPreviousMonth = () => {
    const newDate = new Date(value.getFullYear(), value.getMonth() - 1, 1);
    onChange(newDate);
  };

  const goToNextMonth = () => {
    const newDate = new Date(value.getFullYear(), value.getMonth() + 1, 1);
    onChange(newDate);
  };

  const goToCurrentMonth = () => {
    const now = new Date();
    onChange(new Date(now.getFullYear(), now.getMonth(), 1));
  };

  const isCurrentMonth =
    value.getFullYear() === new Date().getFullYear() && value.getMonth() === new Date().getMonth();

  return (
    <div className={`flex items-center gap-2 ${className}`}>
      <Button variant="ghost" size="sm" onClick={goToPreviousMonth} aria-label="前の月">
        <ChevronLeft className="h-5 w-5" />
      </Button>

      <div className="flex items-center gap-2 min-w-[140px] justify-center">
        <Calendar className="h-5 w-5 text-gray-500" />
        <span className="font-medium text-gray-900">{formatMonth(value)}</span>
      </div>

      <Button
        variant="ghost"
        size="sm"
        onClick={goToNextMonth}
        disabled={isCurrentMonth}
        aria-label="次の月"
      >
        <ChevronRight className="h-5 w-5" />
      </Button>

      {!isCurrentMonth && (
        <Button variant="outline" size="sm" onClick={goToCurrentMonth} className="ml-2">
          今月
        </Button>
      )}
    </div>
  );
}
