'use client';

import { useState, useEffect, useMemo } from 'react';
import {
  Search,
  Filter,
  Download,
  ChevronLeft,
  ChevronRight,
  Loader2,
  AlertTriangle,
  CheckCircle,
  XCircle,
  Clock,
  RefreshCw,
  ExternalLink,
} from 'lucide-react';

type PaymentStatus = 'confirmed' | 'pending' | 'failed' | 'refunded';

interface Payment {
  id: string;
  userId: string;
  userName: string;
  userEmail: string;
  amount: number;
  status: PaymentStatus;
  method: 'pix' | 'credit_card' | 'boleto';
  asaasId: string;
  createdAt: string;
  paidAt: string | null;
  description: string;
}

// Mock data until backend is ready
const mockPayments: Payment[] = Array.from({ length: 75 }, (_, i) => {
  const statuses: PaymentStatus[] = ['confirmed', 'pending', 'failed', 'refunded'];
  const methods: ('pix' | 'credit_card' | 'boleto')[] = ['pix', 'credit_card', 'boleto'];
  const status = i < 5 ? 'failed' : statuses[Math.floor(Math.random() * 4)];
  const createdAt = new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000);

  return {
    id: `pay-${i + 1}`,
    userId: `user-${Math.floor(Math.random() * 50) + 1}`,
    userName: `User ${Math.floor(Math.random() * 50) + 1}`,
    userEmail: `user${Math.floor(Math.random() * 50) + 1}@email.com`,
    amount: [29.90, 49.90, 99.90][Math.floor(Math.random() * 3)],
    status,
    method: methods[Math.floor(Math.random() * 3)],
    asaasId: `pay_${Math.random().toString(36).substring(2, 15)}`,
    createdAt: createdAt.toISOString(),
    paidAt: status === 'confirmed' ? new Date(createdAt.getTime() + Math.random() * 24 * 60 * 60 * 1000).toISOString() : null,
    description: 'Assinatura Premium - Mensal',
  };
});

const statusConfig: Record<PaymentStatus, { label: string; color: string; icon: React.ElementType }> = {
  confirmed: { label: 'Confirmado', color: 'bg-green-100 text-green-800', icon: CheckCircle },
  pending: { label: 'Pendente', color: 'bg-yellow-100 text-yellow-800', icon: Clock },
  failed: { label: 'Falhou', color: 'bg-red-100 text-red-800', icon: XCircle },
  refunded: { label: 'Reembolsado', color: 'bg-gray-100 text-gray-800', icon: RefreshCw },
};

const methodLabels: Record<string, string> = {
  pix: 'PIX',
  credit_card: 'Cartão de Crédito',
  boleto: 'Boleto',
};

export default function AdminPaymentsPage() {
  const [payments, setPayments] = useState<Payment[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | PaymentStatus>('all');
  const [methodFilter, setMethodFilter] = useState<'all' | 'pix' | 'credit_card' | 'boleto'>('all');
  const [page, setPage] = useState(1);
  const [retryingId, setRetryingId] = useState<string | null>(null);
  const pageSize = 10;

  useEffect(() => {
    // TODO: Replace with actual API call
    setTimeout(() => {
      setPayments(mockPayments);
      setIsLoading(false);
    }, 500);
  }, []);

  const filteredPayments = useMemo(() => {
    return payments.filter((payment) => {
      const matchesSearch =
        payment.userEmail.toLowerCase().includes(search.toLowerCase()) ||
        payment.userName.toLowerCase().includes(search.toLowerCase()) ||
        payment.asaasId.toLowerCase().includes(search.toLowerCase());
      const matchesStatus = statusFilter === 'all' || payment.status === statusFilter;
      const matchesMethod = methodFilter === 'all' || payment.method === methodFilter;
      return matchesSearch && matchesStatus && matchesMethod;
    });
  }, [payments, search, statusFilter, methodFilter]);

  const failedPayments = useMemo(() => {
    return payments.filter((p) => p.status === 'failed');
  }, [payments]);

  const paginatedPayments = useMemo(() => {
    const start = (page - 1) * pageSize;
    return filteredPayments.slice(start, start + pageSize);
  }, [filteredPayments, page]);

  const totalPages = Math.ceil(filteredPayments.length / pageSize);

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const formatCurrency = (value: number) => {
    return value.toLocaleString('pt-BR', {
      style: 'currency',
      currency: 'BRL',
    });
  };

  const handleRetry = async (paymentId: string) => {
    setRetryingId(paymentId);
    // TODO: Implement actual retry via ASAAS API
    await new Promise((resolve) => setTimeout(resolve, 1500));
    setRetryingId(null);
    // Show success/error toast
  };

  const handleExportCSV = () => {
    const headers = ['ID ASAAS', 'Usuário', 'Email', 'Valor', 'Status', 'Método', 'Data', 'Data Pagamento'];
    const rows = filteredPayments.map((p) => [
      p.asaasId,
      p.userName,
      p.userEmail,
      p.amount.toFixed(2),
      statusConfig[p.status].label,
      methodLabels[p.method],
      formatDate(p.createdAt),
      p.paidAt ? formatDate(p.paidAt) : '-',
    ]);
    const csv = [headers, ...rows].map((row) => row.join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `pagamentos-${new Date().toISOString().split('T')[0]}.csv`;
    a.click();
  };

  const totalRevenue = useMemo(() => {
    return payments
      .filter((p) => p.status === 'confirmed')
      .reduce((sum, p) => sum + p.amount, 0);
  }, [payments]);

  const pendingRevenue = useMemo(() => {
    return payments
      .filter((p) => p.status === 'pending')
      .reduce((sum, p) => sum + p.amount, 0);
  }, [payments]);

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
          <h1 className="text-2xl font-bold text-gray-900">Pagamentos</h1>
          <p className="text-gray-500">{filteredPayments.length} pagamentos encontrados</p>
        </div>
        <button
          onClick={handleExportCSV}
          className="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 rounded-lg hover:bg-gray-50"
        >
          <Download className="w-4 h-4" />
          Exportar CSV
        </button>
      </div>

      {/* Summary Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Receita Confirmada (30 dias)</p>
          <p className="text-2xl font-bold text-green-600">{formatCurrency(totalRevenue)}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Pendente</p>
          <p className="text-2xl font-bold text-yellow-600">{formatCurrency(pendingRevenue)}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-4">
          <p className="text-sm text-gray-500">Pagamentos Falhos</p>
          <p className="text-2xl font-bold text-red-600">{failedPayments.length}</p>
        </div>
      </div>

      {/* Failed Payments Alert */}
      {failedPayments.length > 0 && (
        <div className="bg-red-50 border border-red-200 rounded-lg p-4">
          <div className="flex items-start gap-3">
            <AlertTriangle className="w-5 h-5 text-red-600 mt-0.5" />
            <div>
              <h3 className="font-medium text-red-800">
                {failedPayments.length} pagamentos falharam
              </h3>
              <p className="text-sm text-red-700 mt-1">
                Estes pagamentos precisam de atenção. Você pode tentar processá-los novamente ou
                entrar em contato com os clientes.
              </p>
              <button
                onClick={() => setStatusFilter('failed')}
                className="mt-2 text-sm font-medium text-red-700 hover:text-red-800"
              >
                Ver pagamentos falhos →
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
            placeholder="Buscar por email, nome ou ID ASAAS..."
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
            <option value="confirmed">Confirmado</option>
            <option value="pending">Pendente</option>
            <option value="failed">Falhou</option>
            <option value="refunded">Reembolsado</option>
          </select>

          <select
            value={methodFilter}
            onChange={(e) => {
              setMethodFilter(e.target.value as typeof methodFilter);
              setPage(1);
            }}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="all">Todos os métodos</option>
            <option value="pix">PIX</option>
            <option value="credit_card">Cartão de Crédito</option>
            <option value="boleto">Boleto</option>
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="bg-white rounded-lg shadow overflow-hidden">
        <table className="w-full">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                ID ASAAS
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Usuário
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Valor
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Status
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Método
              </th>
              <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Data
              </th>
              <th className="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                Ações
              </th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-200">
            {paginatedPayments.map((payment) => {
              const StatusIcon = statusConfig[payment.status].icon;
              return (
                <tr key={payment.id} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap">
                    <code className="text-sm text-gray-600 bg-gray-100 px-2 py-1 rounded">
                      {payment.asaasId}
                    </code>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div>
                      <p className="text-sm font-medium text-gray-900">{payment.userName}</p>
                      <p className="text-sm text-gray-500">{payment.userEmail}</p>
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <p className="text-sm font-medium text-gray-900">
                      {formatCurrency(payment.amount)}
                    </p>
                    <p className="text-xs text-gray-500">{payment.description}</p>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <span
                      className={`inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-medium ${statusConfig[payment.status].color}`}
                    >
                      <StatusIcon className="w-3 h-3" />
                      {statusConfig[payment.status].label}
                    </span>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {methodLabels[payment.method]}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <p className="text-sm text-gray-900">{formatDate(payment.createdAt)}</p>
                    {payment.paidAt && (
                      <p className="text-xs text-gray-500">
                        Pago: {formatDate(payment.paidAt)}
                      </p>
                    )}
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-right text-sm">
                    <div className="flex items-center justify-end gap-2">
                      {payment.status === 'failed' && (
                        <button
                          onClick={() => handleRetry(payment.id)}
                          disabled={retryingId === payment.id}
                          className="flex items-center gap-1 px-3 py-1.5 text-sm font-medium text-white bg-red-600 rounded-lg hover:bg-red-700 disabled:opacity-50"
                        >
                          {retryingId === payment.id ? (
                            <Loader2 className="w-4 h-4 animate-spin" />
                          ) : (
                            <RefreshCw className="w-4 h-4" />
                          )}
                          Retentar
                        </button>
                      )}
                      <a
                        href={`https://www.asaas.com/pagamentos/${payment.asaasId}`}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="p-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-lg"
                        title="Ver no ASAAS"
                      >
                        <ExternalLink className="w-4 h-4" />
                      </a>
                    </div>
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
            {Math.min(page * pageSize, filteredPayments.length)} de {filteredPayments.length}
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
