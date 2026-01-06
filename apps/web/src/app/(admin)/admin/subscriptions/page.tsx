'use client';

import { useState, useEffect, useMemo } from 'react';
import {
  Search,
  Filter,
  Download,
  ChevronLeft,
  ChevronRight,
  Loader2,
  Crown,
  CheckCircle,
  XCircle,
  Clock,
  AlertTriangle,
  Calendar,
  RefreshCw,
} from 'lucide-react';

type SubscriptionStatus = 'active' | 'canceled' | 'past_due' | 'trialing';
type BillingCycle = 'monthly' | 'yearly';

interface Subscription {
  id: string;
  userId: string;
  userName: string;
  userEmail: string;
  plan: 'premium';
  billingCycle: BillingCycle;
  status: SubscriptionStatus;
  amount: number;
  startedAt: string;
  currentPeriodEnd: string;
  canceledAt: string | null;
  asaasSubscriptionId: string;
}

// Mock data
const mockSubscriptions: Subscription[] = Array.from({ length: 52 }, (_, i) => {
  const statuses: SubscriptionStatus[] = ['active', 'canceled', 'past_due', 'trialing'];
  const cycles: BillingCycle[] = ['monthly', 'yearly'];
  const status = i < 3 ? 'past_due' : i < 8 ? 'canceled' : statuses[0];
  const cycle = cycles[Math.floor(Math.random() * 2)];
  const startedAt = new Date(Date.now() - Math.random() * 180 * 24 * 60 * 60 * 1000);

  return {
    id: `sub-${i + 1}`,
    userId: `user-${i + 1}`,
    userName: `Subscriber ${i + 1}`,
    userEmail: `subscriber${i + 1}@email.com`,
    plan: 'premium',
    billingCycle: cycle,
    status,
    amount: cycle === 'monthly' ? 29.90 : 299.00,
    startedAt: startedAt.toISOString(),
    currentPeriodEnd: new Date(startedAt.getTime() + (cycle === 'monthly' ? 30 : 365) * 24 * 60 * 60 * 1000).toISOString(),
    canceledAt: status === 'canceled' ? new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString() : null,
    asaasSubscriptionId: `sub_${Math.random().toString(36).substring(2, 15)}`,
  };
});

const statusConfig: Record<SubscriptionStatus, { label: string; color: string; icon: React.ElementType }> = {
  active: { label: 'Ativa', color: 'bg-green-100 text-green-800', icon: CheckCircle },
  canceled: { label: 'Cancelada', color: 'bg-gray-100 text-gray-800', icon: XCircle },
  past_due: { label: 'Pagamento Pendente', color: 'bg-red-100 text-red-800', icon: AlertTriangle },
  trialing: { label: 'Período de Teste', color: 'bg-blue-100 text-blue-800', icon: Clock },
};

const cycleLabels: Record<BillingCycle, string> = {
  monthly: 'Mensal',
  yearly: 'Anual',
};

export default function AdminSubscriptionsPage() {
  const [subscriptions, setSubscriptions] = useState<Subscription[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | SubscriptionStatus>('all');
  const [cycleFilter, setCycleFilter] = useState<'all' | BillingCycle>('all');
  const [page, setPage] = useState(1);
  const pageSize = 10;

  useEffect(() => {
    // TODO: Replace with actual API call
    setTimeout(() => {
      setSubscriptions(mockSubscriptions);
      setIsLoading(false);
    }, 500);
  }, []);

  const filteredSubscriptions = useMemo(() => {
    return subscriptions.filter((sub) => {
      const matchesSearch =
        sub.userEmail.toLowerCase().includes(search.toLowerCase()) ||
        sub.userName.toLowerCase().includes(search.toLowerCase()) ||
        sub.asaasSubscriptionId.toLowerCase().includes(search.toLowerCase());
      const matchesStatus = statusFilter === 'all' || sub.status === statusFilter;
      const matchesCycle = cycleFilter === 'all' || sub.billingCycle === cycleFilter;
      return matchesSearch && matchesStatus && matchesCycle;
    });
  }, [subscriptions, search, statusFilter, cycleFilter]);

  const paginatedSubscriptions = useMemo(() => {
    const start = (page - 1) * pageSize;
    return filteredSubscriptions.slice(start, start + pageSize);
  }, [filteredSubscriptions, page]);

  const totalPages = Math.ceil(filteredSubscriptions.length / pageSize);

  // Stats
  const stats = useMemo(() => {
    const active = subscriptions.filter((s) => s.status === 'active').length;
    const pastDue = subscriptions.filter((s) => s.status === 'past_due').length;
    const canceled = subscriptions.filter((s) => s.status === 'canceled').length;
    const monthly = subscriptions.filter((s) => s.billingCycle === 'monthly' && s.status === 'active').length;
    const yearly = subscriptions.filter((s) => s.billingCycle === 'yearly' && s.status === 'active').length;
    const mrr = subscriptions
      .filter((s) => s.status === 'active')
      .reduce((sum, s) => sum + (s.billingCycle === 'monthly' ? s.amount : s.amount / 12), 0);

    return { active, pastDue, canceled, monthly, yearly, mrr };
  }, [subscriptions]);

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
    });
  };

  const formatCurrency = (value: number) => {
    return value.toLocaleString('pt-BR', {
      style: 'currency',
      currency: 'BRL',
    });
  };

  const getDaysUntilRenewal = (periodEnd: string) => {
    const days = Math.ceil((new Date(periodEnd).getTime() - Date.now()) / (1000 * 60 * 60 * 24));
    return days;
  };

  const handleExportCSV = () => {
    const headers = ['ID ASAAS', 'Usuário', 'Email', 'Plano', 'Ciclo', 'Valor', 'Status', 'Início', 'Próxima Renovação'];
    const rows = filteredSubscriptions.map((s) => [
      s.asaasSubscriptionId,
      s.userName,
      s.userEmail,
      'Premium',
      cycleLabels[s.billingCycle],
      s.amount.toFixed(2),
      statusConfig[s.status].label,
      formatDate(s.startedAt),
      formatDate(s.currentPeriodEnd),
    ]);
    const csv = [headers, ...rows].map((row) => row.join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `assinaturas-${new Date().toISOString().split('T')[0]}.csv`;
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
          <h1 className="text-2xl font-bold text-gray-900">Assinaturas</h1>
          <p className="text-gray-500">{filteredSubscriptions.length} assinaturas encontradas</p>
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
      <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Ativas</p>
          <p className="text-2xl font-bold text-green-600">{stats.active}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Pagamento Pendente</p>
          <p className="text-2xl font-bold text-red-600">{stats.pastDue}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Canceladas</p>
          <p className="text-2xl font-bold text-gray-600">{stats.canceled}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Mensais</p>
          <p className="text-2xl font-bold text-blue-600">{stats.monthly}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Anuais</p>
          <p className="text-2xl font-bold text-purple-600">{stats.yearly}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">MRR</p>
          <p className="text-2xl font-bold text-gray-900">{formatCurrency(stats.mrr)}</p>
        </div>
      </div>

      {/* Past Due Alert */}
      {stats.pastDue > 0 && (
        <div className="bg-red-50 border border-red-200 rounded-lg p-4">
          <div className="flex items-start gap-3">
            <AlertTriangle className="w-5 h-5 text-red-600 mt-0.5" />
            <div>
              <h3 className="font-medium text-red-800">
                {stats.pastDue} assinatura(s) com pagamento pendente
              </h3>
              <p className="text-sm text-red-700 mt-1">
                Estas assinaturas podem ser canceladas automaticamente se o pagamento não for regularizado.
              </p>
              <button
                onClick={() => setStatusFilter('past_due')}
                className="mt-2 text-sm font-medium text-red-700 hover:text-red-800"
              >
                Ver assinaturas pendentes →
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Filters */}
      <div className="flex flex-wrap gap-4">
        <div className="relative flex-1 min-w-[250px]">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400" />
          <input
            type="text"
            placeholder="Buscar por email, nome ou ID..."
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
            value={statusFilter}
            onChange={(e) => {
              setStatusFilter(e.target.value as typeof statusFilter);
              setPage(1);
            }}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="all">Todos os status</option>
            <option value="active">Ativa</option>
            <option value="past_due">Pagamento Pendente</option>
            <option value="canceled">Cancelada</option>
            <option value="trialing">Período de Teste</option>
          </select>

          <select
            value={cycleFilter}
            onChange={(e) => {
              setCycleFilter(e.target.value as typeof cycleFilter);
              setPage(1);
            }}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="all">Todos os ciclos</option>
            <option value="monthly">Mensal</option>
            <option value="yearly">Anual</option>
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="bg-white rounded-lg shadow overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Assinante
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Plano
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Status
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Valor
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Início
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Renovação
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-200">
            {paginatedSubscriptions.map((sub) => {
              const StatusIcon = statusConfig[sub.status].icon;
              const daysUntilRenewal = getDaysUntilRenewal(sub.currentPeriodEnd);

              return (
                <tr key={sub.id} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div>
                      <p className="text-sm font-medium text-gray-900">{sub.userName}</p>
                      <p className="text-sm text-gray-500">{sub.userEmail}</p>
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div className="flex items-center gap-2">
                      <span className="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium bg-amber-100 text-amber-800">
                        <Crown className="w-3 h-3" />
                        Premium
                      </span>
                      <span className="text-xs text-gray-500">
                        {cycleLabels[sub.billingCycle]}
                      </span>
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <span
                      className={`inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium ${statusConfig[sub.status].color}`}
                    >
                      <StatusIcon className="w-3 h-3" />
                      {statusConfig[sub.status].label}
                    </span>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <p className="text-sm font-medium text-gray-900">
                      {formatCurrency(sub.amount)}
                    </p>
                    <p className="text-xs text-gray-500">
                      /{sub.billingCycle === 'monthly' ? 'mês' : 'ano'}
                    </p>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {formatDate(sub.startedAt)}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    {sub.status === 'active' ? (
                      <div>
                        <p className="text-sm text-gray-900">{formatDate(sub.currentPeriodEnd)}</p>
                        <p className={`text-xs ${daysUntilRenewal <= 7 ? 'text-amber-600' : 'text-gray-500'}`}>
                          {daysUntilRenewal <= 0 ? 'Hoje' : `Em ${daysUntilRenewal} dias`}
                        </p>
                      </div>
                    ) : sub.status === 'canceled' && sub.canceledAt ? (
                      <div>
                        <p className="text-sm text-gray-500">Cancelada em</p>
                        <p className="text-sm text-gray-900">{formatDate(sub.canceledAt)}</p>
                      </div>
                    ) : (
                      <span className="text-sm text-gray-400">-</span>
                    )}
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
            {Math.min(page * pageSize, filteredSubscriptions.length)} de {filteredSubscriptions.length}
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
    </div>
  );
}
