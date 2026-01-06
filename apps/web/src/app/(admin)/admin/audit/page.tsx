'use client';

import { useState, useEffect, useMemo } from 'react';
import {
  Search,
  Filter,
  Download,
  ChevronLeft,
  ChevronRight,
  Loader2,
  Shield,
  User,
  Settings,
  CreditCard,
  Key,
  AlertTriangle,
  LogIn,
  LogOut,
} from 'lucide-react';

type AuditAction =
  | 'login'
  | 'logout'
  | 'password_change'
  | 'subscription_create'
  | 'subscription_cancel'
  | 'payment_success'
  | 'payment_failed'
  | 'user_create'
  | 'user_update'
  | 'admin_access'
  | 'settings_change';

type AuditSeverity = 'info' | 'warning' | 'critical';

interface AuditLog {
  id: string;
  action: AuditAction;
  severity: AuditSeverity;
  userId: string;
  userName: string;
  userEmail: string;
  ipAddress: string;
  userAgent: string;
  details: string;
  createdAt: string;
}

// Mock data
const mockAuditLogs: AuditLog[] = Array.from({ length: 100 }, (_, i) => {
  const actions: AuditAction[] = [
    'login', 'logout', 'password_change', 'subscription_create',
    'subscription_cancel', 'payment_success', 'payment_failed',
    'user_create', 'admin_access', 'settings_change'
  ];
  const action = actions[Math.floor(Math.random() * actions.length)];

  let severity: AuditSeverity = 'info';
  if (['payment_failed', 'subscription_cancel'].includes(action)) severity = 'warning';
  if (['admin_access', 'password_change', 'settings_change'].includes(action)) severity = 'critical';

  return {
    id: `audit-${i + 1}`,
    action,
    severity,
    userId: `user-${Math.floor(Math.random() * 50) + 1}`,
    userName: `User ${Math.floor(Math.random() * 50) + 1}`,
    userEmail: `user${Math.floor(Math.random() * 50) + 1}@email.com`,
    ipAddress: `${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}.${Math.floor(Math.random() * 255)}`,
    userAgent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0',
    details: getActionDetails(action),
    createdAt: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
  };
});

function getActionDetails(action: AuditAction): string {
  const details: Record<AuditAction, string> = {
    login: 'Login realizado com sucesso',
    logout: 'Logout realizado',
    password_change: 'Senha alterada com sucesso',
    subscription_create: 'Nova assinatura Premium criada',
    subscription_cancel: 'Assinatura cancelada pelo usuário',
    payment_success: 'Pagamento processado com sucesso - R$ 29,90',
    payment_failed: 'Falha no processamento do pagamento',
    user_create: 'Nova conta criada',
    user_update: 'Perfil atualizado',
    admin_access: 'Acesso ao painel administrativo',
    settings_change: 'Configurações do sistema alteradas',
  };
  return details[action];
}

const actionConfig: Record<AuditAction, { label: string; icon: React.ElementType }> = {
  login: { label: 'Login', icon: LogIn },
  logout: { label: 'Logout', icon: LogOut },
  password_change: { label: 'Alteração de Senha', icon: Key },
  subscription_create: { label: 'Nova Assinatura', icon: CreditCard },
  subscription_cancel: { label: 'Cancelamento', icon: CreditCard },
  payment_success: { label: 'Pagamento OK', icon: CreditCard },
  payment_failed: { label: 'Pagamento Falhou', icon: AlertTriangle },
  user_create: { label: 'Novo Usuário', icon: User },
  user_update: { label: 'Atualização', icon: User },
  admin_access: { label: 'Acesso Admin', icon: Shield },
  settings_change: { label: 'Configurações', icon: Settings },
};

const severityConfig: Record<AuditSeverity, { label: string; color: string }> = {
  info: { label: 'Info', color: 'bg-blue-100 text-blue-800' },
  warning: { label: 'Alerta', color: 'bg-yellow-100 text-yellow-800' },
  critical: { label: 'Crítico', color: 'bg-red-100 text-red-800' },
};

export default function AdminAuditPage() {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [actionFilter, setActionFilter] = useState<'all' | AuditAction>('all');
  const [severityFilter, setSeverityFilter] = useState<'all' | AuditSeverity>('all');
  const [page, setPage] = useState(1);
  const pageSize = 15;

  useEffect(() => {
    // TODO: Replace with actual API call
    setTimeout(() => {
      // Sort by date, most recent first
      setLogs(mockAuditLogs.sort((a, b) =>
        new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
      ));
      setIsLoading(false);
    }, 500);
  }, []);

  const filteredLogs = useMemo(() => {
    return logs.filter((log) => {
      const matchesSearch =
        log.userEmail.toLowerCase().includes(search.toLowerCase()) ||
        log.userName.toLowerCase().includes(search.toLowerCase()) ||
        log.ipAddress.includes(search) ||
        log.details.toLowerCase().includes(search.toLowerCase());
      const matchesAction = actionFilter === 'all' || log.action === actionFilter;
      const matchesSeverity = severityFilter === 'all' || log.severity === severityFilter;
      return matchesSearch && matchesAction && matchesSeverity;
    });
  }, [logs, search, actionFilter, severityFilter]);

  const paginatedLogs = useMemo(() => {
    const start = (page - 1) * pageSize;
    return filteredLogs.slice(start, start + pageSize);
  }, [filteredLogs, page]);

  const totalPages = Math.ceil(filteredLogs.length / pageSize);

  // Stats
  const stats = useMemo(() => {
    const today = new Date();
    today.setHours(0, 0, 0, 0);

    const todayLogs = logs.filter(l => new Date(l.createdAt) >= today);
    const criticalLogs = logs.filter(l => l.severity === 'critical');
    const warningLogs = logs.filter(l => l.severity === 'warning');
    const loginLogs = logs.filter(l => l.action === 'login');

    return {
      total: logs.length,
      today: todayLogs.length,
      critical: criticalLogs.length,
      warning: warningLogs.length,
      logins: loginLogs.length,
    };
  }, [logs]);

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  const handleExportCSV = () => {
    const headers = ['Data', 'Ação', 'Severidade', 'Usuário', 'Email', 'IP', 'Detalhes'];
    const rows = filteredLogs.map((l) => [
      formatDate(l.createdAt),
      actionConfig[l.action].label,
      severityConfig[l.severity].label,
      l.userName,
      l.userEmail,
      l.ipAddress,
      l.details,
    ]);
    const csv = [headers, ...rows].map((row) => row.join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `auditoria-${new Date().toISOString().split('T')[0]}.csv`;
    a.click();
  };

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-blue-600" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Auditoria</h1>
          <p className="text-gray-500">Registro de atividades do sistema</p>
        </div>
        <button
          onClick={handleExportCSV}
          className="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 rounded-lg hover:bg-gray-50"
        >
          <Download className="w-4 h-4" />
          Exportar CSV
        </button>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Total (7 dias)</p>
          <p className="text-2xl font-bold text-gray-900">{stats.total}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Hoje</p>
          <p className="text-2xl font-bold text-blue-600">{stats.today}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Críticos</p>
          <p className="text-2xl font-bold text-red-600">{stats.critical}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Alertas</p>
          <p className="text-2xl font-bold text-yellow-600">{stats.warning}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Logins</p>
          <p className="text-2xl font-bold text-green-600">{stats.logins}</p>
        </div>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap gap-4">
        <div className="relative flex-1 min-w-[250px]">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
          <input
            type="text"
            placeholder="Buscar por email, nome, IP ou detalhes..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
            className="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
          />
        </div>

        <div className="flex items-center gap-2">
          <Filter className="w-5 h-5 text-gray-400" />
          <select
            value={actionFilter}
            onChange={(e) => {
              setActionFilter(e.target.value as typeof actionFilter);
              setPage(1);
            }}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="all">Todas as ações</option>
            <option value="login">Login</option>
            <option value="logout">Logout</option>
            <option value="password_change">Alteração de Senha</option>
            <option value="subscription_create">Nova Assinatura</option>
            <option value="subscription_cancel">Cancelamento</option>
            <option value="payment_success">Pagamento OK</option>
            <option value="payment_failed">Pagamento Falhou</option>
            <option value="admin_access">Acesso Admin</option>
          </select>

          <select
            value={severityFilter}
            onChange={(e) => {
              setSeverityFilter(e.target.value as typeof severityFilter);
              setPage(1);
            }}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="all">Todas as severidades</option>
            <option value="info">Info</option>
            <option value="warning">Alerta</option>
            <option value="critical">Crítico</option>
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="bg-white rounded-lg shadow overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Data/Hora
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Ação
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Severidade
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Usuário
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                IP
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Detalhes
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-200">
            {paginatedLogs.map((log) => {
              const ActionIcon = actionConfig[log.action].icon;
              return (
                <tr key={log.id} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {formatDate(log.createdAt)}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div className="flex items-center gap-2">
                      <ActionIcon className="w-4 h-4 text-gray-400" />
                      <span className="text-sm text-gray-900">
                        {actionConfig[log.action].label}
                      </span>
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <span
                      className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${severityConfig[log.severity].color}`}
                    >
                      {severityConfig[log.severity].label}
                    </span>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div>
                      <p className="text-sm font-medium text-gray-900">{log.userName}</p>
                      <p className="text-sm text-gray-500">{log.userEmail}</p>
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <code className="text-sm text-gray-600 bg-gray-100 px-2 py-1 rounded">
                      {log.ipAddress}
                    </code>
                  </td>
                  <td className="px-6 py-4">
                    <p className="text-sm text-gray-600 max-w-xs truncate" title={log.details}>
                      {log.details}
                    </p>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>

        {/* Pagination */}
        <div className="flex items-center justify-between px-6 py-3 border-t border-gray-200">
          <p className="text-sm text-gray-500">
            Mostrando {(page - 1) * pageSize + 1} a{' '}
            {Math.min(page * pageSize, filteredLogs.length)} de {filteredLogs.length}
          </p>
          <div className="flex items-center gap-2">
            <button
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={page === 1}
              className="p-2 border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronLeft className="w-5 h-5" />
            </button>
            <span className="text-sm text-gray-700">
              Página {page} de {totalPages}
            </span>
            <button
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              disabled={page === totalPages}
              className="p-2 border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              <ChevronRight className="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>

      {/* Security Notice */}
      <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
        <div className="flex items-start gap-3">
          <Shield className="w-5 h-5 text-blue-600 mt-0.5" />
          <div>
            <h3 className="font-medium text-blue-800">Política de Retenção</h3>
            <p className="text-sm text-blue-700 mt-1">
              Os logs de auditoria são mantidos por 90 dias. Eventos críticos são mantidos por 1 ano para fins de compliance.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
