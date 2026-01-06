'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import { User, Lock, FileText, BarChart3, LogOut, Loader2, Check } from 'lucide-react';
import { useAuth } from '@/hooks';
import { api, UsageStats } from '@/lib/api';

/**
 * Account Page Component
 *
 * User account management dashboard with profile info, password change, and usage stats.
 *
 * Features:
 * - Profile information display (name, email, plan)
 * - Password change form with validation
 * - Service usage statistics (daily/monthly)
 * - Premium upgrade CTA for free users
 *
 * Responsive layout:
 * - Mobile: Single column, stacked sections
 * - Desktop (lg+): 2-column main + 1-column sidebar
 *
 * @returns Account page with user settings
 */
export default function AccountPage() {
  const { user, logout, isLoading: authLoading } = useAuth();
  const [usageStats, setUsageStats] = useState<UsageStats | null>(null);
  const [isLoadingStats, setIsLoadingStats] = useState(true);

  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [isChangingPassword, setIsChangingPassword] = useState(false);
  const [passwordMessage, setPasswordMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

  useEffect(() => {
    const fetchUsage = async () => {
      setIsLoadingStats(true);
      const response = await api.getUsageStats();
      if (response.success && response.data) {
        setUsageStats(response.data);
      }
      setIsLoadingStats(false);
    };
    fetchUsage();
  }, []);

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    setPasswordMessage(null);

    if (newPassword !== confirmPassword) {
      setPasswordMessage({ type: 'error', text: 'As senhas não coincidem' });
      return;
    }

    if (newPassword.length < 8) {
      setPasswordMessage({ type: 'error', text: 'A nova senha deve ter pelo menos 8 caracteres' });
      return;
    }

    setIsChangingPassword(true);
    const response = await api.updatePassword(currentPassword, newPassword);
    setIsChangingPassword(false);

    if (response.success) {
      setPasswordMessage({ type: 'success', text: 'Senha alterada com sucesso!' });
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
    } else {
      setPasswordMessage({ type: 'error', text: response.error?.message || 'Erro ao alterar senha' });
    }
  };

  const handleLogout = async () => {
    await logout();
  };

  if (authLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-blue-600" />
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex items-center justify-between">
            <Link href="/" className="flex items-center gap-2">
              <FileText className="w-8 h-8 text-blue-600" />
              <span className="text-xl font-bold text-gray-900">PDF Brasil</span>
            </Link>
            <nav className="flex items-center gap-4">
              <Link href="/account" className="text-blue-600 font-medium">
                Minha Conta
              </Link>
              <Link href="/subscription" className="text-gray-600 hover:text-gray-900">
                Assinatura
              </Link>
              <button
                onClick={handleLogout}
                className="flex items-center gap-1 text-gray-600 hover:text-gray-900"
              >
                <LogOut className="w-4 h-4" />
                Sair
              </button>
            </nav>
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <h1 className="text-2xl font-bold text-gray-900 mb-8">Minha Conta</h1>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          <div className="lg:col-span-2 space-y-6">
            <div className="bg-white rounded-lg shadow p-6">
              <h2 className="text-lg font-semibold text-gray-900 mb-4 flex items-center gap-2">
                <User className="w-5 h-5" />
                Informações do Perfil
              </h2>
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-500">Nome</label>
                  <p className="mt-1 text-gray-900">{user?.name || 'Não informado'}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-500">Email</label>
                  <p className="mt-1 text-gray-900">{user?.email || 'Não informado'}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-500">Plano</label>
                  <p className="mt-1">
                    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                      user?.plan === 'premium' ? 'bg-blue-100 text-blue-800' : 'bg-gray-100 text-gray-800'
                    }`}>
                      {user?.plan === 'premium' ? 'Premium' : 'Gratuito'}
                    </span>
                  </p>
                </div>
              </div>
            </div>

            <div className="bg-white rounded-lg shadow p-6">
              <h2 className="text-lg font-semibold text-gray-900 mb-4 flex items-center gap-2">
                <Lock className="w-5 h-5" />
                Alterar Senha
              </h2>
              <form onSubmit={handleChangePassword} className="space-y-4">
                {passwordMessage && (
                  <div className={`p-3 rounded-lg ${
                    passwordMessage.type === 'success' ? 'bg-green-50 border border-green-200' : 'bg-red-50 border border-red-200'
                  }`}>
                    <p className={`text-sm ${passwordMessage.type === 'success' ? 'text-green-600' : 'text-red-600'}`}>
                      {passwordMessage.text}
                    </p>
                  </div>
                )}
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Senha atual</label>
                  <input
                    type="password"
                    value={currentPassword}
                    onChange={(e) => setCurrentPassword(e.target.value)}
                    className="w-full p-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Nova senha</label>
                  <input
                    type="password"
                    value={newPassword}
                    onChange={(e) => setNewPassword(e.target.value)}
                    className="w-full p-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">Confirmar nova senha</label>
                  <input
                    type="password"
                    value={confirmPassword}
                    onChange={(e) => setConfirmPassword(e.target.value)}
                    className="w-full p-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                  />
                </div>
                <button
                  type="submit"
                  disabled={isChangingPassword || !currentPassword || !newPassword || !confirmPassword}
                  className="w-full sm:w-auto px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  {isChangingPassword ? (
                    <>
                      <Loader2 className="w-4 h-4 mr-2 inline animate-spin" />
                      Alterando...
                    </>
                  ) : (
                    'Alterar senha'
                  )}
                </button>
              </form>
            </div>
          </div>

          <div className="space-y-6">
            <div className="bg-white rounded-lg shadow p-6">
              <h2 className="text-lg font-semibold text-gray-900 mb-4 flex items-center gap-2">
                <BarChart3 className="w-5 h-5" />
                Uso do Serviço
              </h2>
              {isLoadingStats ? (
                <div className="flex items-center justify-center py-8">
                  <Loader2 className="w-6 h-6 animate-spin text-blue-600" />
                </div>
              ) : usageStats ? (
                <div className="space-y-4">
                  <div>
                    <div className="flex justify-between text-sm">
                      <span className="text-gray-500">Operações hoje</span>
                      <span className="font-medium">{usageStats.daily.used} / {usageStats.daily.limit === -1 ? '∞' : usageStats.daily.limit}</span>
                    </div>
                    {user?.plan === 'free' && usageStats.daily.limit > 0 && (
                      <div className="mt-1 w-full bg-gray-200 rounded-full h-2">
                        <div
                          className="bg-blue-600 h-2 rounded-full"
                          style={{ width: `${Math.min((usageStats.daily.used / usageStats.daily.limit) * 100, 100)}%` }}
                        />
                      </div>
                    )}
                  </div>
                  <div className="flex justify-between text-sm">
                    <span className="text-gray-500">Este mês</span>
                    <span className="font-medium">{usageStats.monthly.used} / {usageStats.monthly.limit === -1 ? '∞' : usageStats.monthly.limit}</span>
                  </div>
                </div>
              ) : (
                <p className="text-gray-500 text-sm">Não foi possível carregar estatísticas</p>
              )}
            </div>

            {user?.plan === 'free' && (
              <div className="bg-gradient-to-br from-blue-600 to-blue-700 rounded-lg shadow p-6 text-white">
                <h3 className="font-semibold mb-2">Upgrade para Premium</h3>
                <ul className="text-sm space-y-2 mb-4">
                  <li className="flex items-center gap-2">
                    <Check className="w-4 h-4" />
                    Operações ilimitadas
                  </li>
                  <li className="flex items-center gap-2">
                    <Check className="w-4 h-4" />
                    Arquivos até 100MB
                  </li>
                  <li className="flex items-center gap-2">
                    <Check className="w-4 h-4" />
                    Sem marca d'água
                  </li>
                  <li className="flex items-center gap-2">
                    <Check className="w-4 h-4" />
                    Prioridade na fila
                  </li>
                </ul>
                <Link
                  href="/subscription"
                  className="block w-full text-center px-4 py-2 bg-white text-blue-600 rounded-lg font-medium hover:bg-gray-100"
                >
                  Ver planos
                </Link>
              </div>
            )}
          </div>
        </div>
      </main>
    </div>
  );
}
