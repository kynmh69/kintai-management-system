'use client';

import { useEffect } from 'react';
import { AlertTriangle } from 'lucide-react';

// =============================================================================
// Global Error Page
// =============================================================================

interface ErrorPageProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export default function Error({ error, reset }: ErrorPageProps) {
  useEffect(() => {
    // Log error to console (could be sent to monitoring service)
    console.error('Application error:', error);
  }, [error]);

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-gray-50 px-4">
      <div className="text-center">
        <div className="mx-auto mb-6 flex h-16 w-16 items-center justify-center rounded-full bg-red-100">
          <AlertTriangle className="h-8 w-8 text-red-600" />
        </div>
        <h1 className="text-2xl font-bold text-gray-900">エラーが発生しました</h1>
        <p className="mt-2 text-gray-600">
          予期しないエラーが発生しました。しばらくしてから再度お試しください。
        </p>
        {error.digest && <p className="mt-2 text-xs text-gray-400">エラーID: {error.digest}</p>}
        <div className="mt-8 flex flex-col gap-4 sm:flex-row sm:justify-center">
          <button
            onClick={reset}
            className="rounded-lg bg-primary-600 px-6 py-3 text-sm font-medium text-white transition hover:bg-primary-700"
          >
            再試行
          </button>
          <a
            href="/"
            className="rounded-lg border border-gray-300 bg-white px-6 py-3 text-sm font-medium text-gray-700 transition hover:bg-gray-50"
          >
            ホームに戻る
          </a>
        </div>
      </div>
    </div>
  );
}
