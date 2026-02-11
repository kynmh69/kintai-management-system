'use client';

import { useState } from 'react';
import { Button, Input, Card, CardHeader, CardContent } from '@/components/ui';
import { adminApi } from '@/lib/api';
import { UserPlus, AlertCircle, CheckCircle } from 'lucide-react';
import type { User } from '@/types';

// =============================================================================
// Employee Form Component
// =============================================================================

interface EmployeeFormProps {
  onSuccess?: (employee: User) => void;
  onCancel?: () => void;
  className?: string;
}

export function EmployeeForm({ onSuccess, onCancel, className = '' }: EmployeeFormProps) {
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setSuccess(null);

    // Validation
    if (!name.trim()) {
      setError('名前を入力してください');
      return;
    }
    if (!email.trim()) {
      setError('メールアドレスを入力してください');
      return;
    }
    if (password.length < 8) {
      setError('パスワードは8文字以上で入力してください');
      return;
    }
    if (password !== confirmPassword) {
      setError('パスワードが一致しません');
      return;
    }

    setIsLoading(true);
    try {
      const response = await adminApi.createEmployee({
        email: email.trim(),
        password,
        name: name.trim(),
      });

      setSuccess('従業員を登録しました');
      setName('');
      setEmail('');
      setPassword('');
      setConfirmPassword('');
      onSuccess?.(response.employee);
    } catch (err) {
      const message = err instanceof Error ? err.message : '従業員の登録に失敗しました';
      setError(message);
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Card className={className}>
      <CardHeader title="新規従業員登録" description="新しい従業員アカウントを作成します" />
      <CardContent>
        <form onSubmit={handleSubmit} className="space-y-4">
          {error && (
            <div className="flex items-center gap-2 p-3 bg-red-50 border border-red-200 rounded-lg text-red-700 text-sm">
              <AlertCircle className="h-4 w-4 flex-shrink-0" />
              <span>{error}</span>
            </div>
          )}

          {success && (
            <div className="flex items-center gap-2 p-3 bg-green-50 border border-green-200 rounded-lg text-green-700 text-sm">
              <CheckCircle className="h-4 w-4 flex-shrink-0" />
              <span>{success}</span>
            </div>
          )}

          <Input
            label="名前"
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="山田 太郎"
            required
          />

          <Input
            label="メールアドレス"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="employee@example.com"
            required
          />

          <Input
            label="パスワード"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder="8文字以上"
            required
          />

          <Input
            label="パスワード（確認）"
            type="password"
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            placeholder="パスワードを再入力"
            required
          />

          <div className="flex gap-3 pt-2">
            <Button type="submit" isLoading={isLoading} leftIcon={<UserPlus className="h-5 w-5" />}>
              登録する
            </Button>
            {onCancel && (
              <Button type="button" variant="ghost" onClick={onCancel}>
                キャンセル
              </Button>
            )}
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
