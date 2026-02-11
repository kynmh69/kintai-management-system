'use client';

// =============================================================================
// Skeleton Loading Component
// =============================================================================

interface SkeletonProps {
  className?: string;
  variant?: 'text' | 'circular' | 'rectangular';
  width?: string | number;
  height?: string | number;
  animation?: 'pulse' | 'wave' | 'none';
}

export function Skeleton({
  className = '',
  variant = 'text',
  width,
  height,
  animation = 'pulse',
}: SkeletonProps) {
  const baseClasses = 'bg-gray-200';

  const variantClasses = {
    text: 'rounded',
    circular: 'rounded-full',
    rectangular: 'rounded-lg',
  };

  const animationClasses = {
    pulse: 'animate-pulse',
    wave: 'animate-shimmer',
    none: '',
  };

  const style: React.CSSProperties = {
    width: width ?? (variant === 'text' ? '100%' : undefined),
    height: height ?? (variant === 'text' ? '1rem' : variant === 'circular' ? width : undefined),
  };

  return (
    <div
      className={`${baseClasses} ${variantClasses[variant]} ${animationClasses[animation]} ${className}`}
      style={style}
      aria-hidden="true"
    />
  );
}

// =============================================================================
// Card Skeleton
// =============================================================================

export function CardSkeleton({ className = '' }: { className?: string }) {
  return (
    <div className={`bg-white rounded-xl shadow-sm border border-gray-200 p-6 ${className}`}>
      <Skeleton variant="text" height={24} width="60%" className="mb-4" />
      <Skeleton variant="text" height={16} width="80%" className="mb-2" />
      <Skeleton variant="text" height={16} width="40%" />
    </div>
  );
}

// =============================================================================
// Table Row Skeleton
// =============================================================================

export function TableRowSkeleton({
  columns = 4,
  className = '',
}: {
  columns?: number;
  className?: string;
}) {
  return (
    <tr className={`animate-pulse ${className}`}>
      {Array.from({ length: columns }).map((_, i) => (
        <td key={i} className="px-6 py-4">
          <Skeleton variant="text" height={16} />
        </td>
      ))}
    </tr>
  );
}

// =============================================================================
// Table Skeleton
// =============================================================================

export function TableSkeleton({
  rows = 5,
  columns = 4,
  className = '',
}: {
  rows?: number;
  columns?: number;
  className?: string;
}) {
  return (
    <div className={`overflow-x-auto ${className}`}>
      <table className="min-w-full divide-y divide-gray-200">
        <thead className="bg-gray-50">
          <tr>
            {Array.from({ length: columns }).map((_, i) => (
              <th key={i} className="px-6 py-3">
                <Skeleton variant="text" height={12} width="80%" />
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="bg-white divide-y divide-gray-200">
          {Array.from({ length: rows }).map((_, i) => (
            <TableRowSkeleton key={i} columns={columns} />
          ))}
        </tbody>
      </table>
    </div>
  );
}

// =============================================================================
// Dashboard Skeleton
// =============================================================================

export function DashboardSkeleton() {
  return (
    <div className="space-y-6">
      {/* Status Card */}
      <CardSkeleton />

      {/* Button Group */}
      <div className="flex gap-4">
        <Skeleton variant="rectangular" width={120} height={48} />
        <Skeleton variant="rectangular" width={120} height={48} />
      </div>

      {/* Time Display */}
      <Skeleton variant="text" height={48} width={200} className="mx-auto" />
    </div>
  );
}

// =============================================================================
// History Page Skeleton
// =============================================================================

export function HistorySkeleton() {
  return (
    <div className="space-y-6">
      {/* Month Picker */}
      <div className="flex items-center gap-4">
        <Skeleton variant="rectangular" width={40} height={40} />
        <Skeleton variant="text" width={150} height={24} />
        <Skeleton variant="rectangular" width={40} height={40} />
      </div>

      {/* Summary Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <CardSkeleton />
        <CardSkeleton />
        <CardSkeleton />
      </div>

      {/* Table */}
      <TableSkeleton rows={10} columns={5} />
    </div>
  );
}
