/**
 * API client for PDF Brasil backend
 * Complete implementation with all 25 tools + auth + payments
 */

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1';

// ============================================================================
// Types
// ============================================================================

export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
  };
}

export interface Job {
  jobId: string;
  status: 'queued' | 'processing' | 'completed' | 'failed';
  progress: number;
  downloadUrl?: string;
  expiresAt?: string;
  error?: string;
  result?: {
    fileName: string;
    fileSize: number;
    pageCount?: number;
  };
}

export interface UploadedFile {
  id: string;
  originalName: string;
  mimeType: string;
  sizeBytes: number;
  pageCount?: number;
  expiresAt: string;
}

export interface User {
  id: string;
  email: string;
  name: string;
  isPremium: boolean;
  plan: 'free' | 'premium';
  createdAt: string;
}

export interface AuthResponse {
  user: User;
  accessToken: string;
  expiresAt: string;
}

export interface UsageStats {
  daily: {
    used: number;
    limit: number;
  };
  monthly: {
    used: number;
    limit: number;
  };
}

export interface Subscription {
  id: string;
  plan: 'free' | 'premium';
  status: 'active' | 'canceled' | 'past_due' | 'trialing';
  billingType: 'monthly' | 'yearly';
  currentPeriodEnd: string;
  cancelAtPeriodEnd: boolean;
  amount: number;
}

// Admin Types
export interface AdminMetricsOverview {
  mrr: number;
  mrrChange: number;
  activeUsers: number;
  activeUsersChange: number;
  premiumUsers: number;
  premiumUsersChange: number;
  conversionRate: number;
  conversionRateChange: number;
  dailySignups: number;
  dailyRevenue: number;
  revenueHistory: { date: string; revenue: number }[];
  signupsHistory: { date: string; signups: number }[];
}

export interface AdminUser {
  id: string;
  email: string;
  name: string;
  plan: 'free' | 'premium';
  status: 'active' | 'inactive';
  createdAt: string;
  lastActivity: string;
  totalOperations: number;
  totalRevenue: number;
}

export interface AdminPayment {
  id: string;
  userId: string;
  userName: string;
  userEmail: string;
  amount: number;
  status: 'confirmed' | 'pending' | 'failed' | 'refunded';
  method: 'pix' | 'credit_card' | 'boleto';
  asaasId: string;
  createdAt: string;
  paidAt: string | null;
  description: string;
}

export interface AdminSubscription {
  id: string;
  userId: string;
  userName: string;
  userEmail: string;
  plan: 'premium';
  billingCycle: 'monthly' | 'yearly';
  status: 'active' | 'canceled' | 'past_due' | 'trialing';
  amount: number;
  startedAt: string;
  currentPeriodEnd: string;
  canceledAt: string | null;
  asaasSubscriptionId: string;
}

export interface AdminRevenueData {
  mrr: number;
  mrrChange: number;
  arr: number;
  totalRevenue: number;
  avgRevenuePerUser: number;
  churnRate: number;
  churnRateChange: number;
  ltv: number;
  monthlyRevenue: { month: string; revenue: number; newMrr: number; churnedMrr: number }[];
  revenueByPlan: { plan: string; revenue: number; users: number }[];
  revenueByMethod: { method: string; revenue: number; count: number }[];
  topCustomers: { name: string; email: string; totalSpent: number; since: string }[];
}

export interface AdminUsageData {
  totalOperations: number;
  operationsChange: number;
  totalFilesProcessed: number;
  totalStorageUsed: number;
  avgProcessingTime: number;
  dailyOperations: { date: string; operations: number; premium: number; free: number }[];
  toolUsage: { tool: string; count: number; percentage: number }[];
  hourlyDistribution: { hour: string; operations: number }[];
  processingStats: { success: number; failed: number; avgTime: number; peakHour: string };
  topUsers: { name: string; email: string; operations: number; plan: string }[];
}

export interface AdminAuditLog {
  id: string;
  action: string;
  severity: 'info' | 'warning' | 'critical';
  userId: string;
  userName: string;
  userEmail: string;
  ipAddress: string;
  userAgent: string;
  details: string;
  createdAt: string;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

// Tool-specific option types
export interface WatermarkOptions {
  text?: string;
  imageFileId?: string;
  position?: 'center' | 'diagonal' | 'top' | 'bottom';
  opacity?: number;
  scale?: number;
  rotation?: number;
  pages?: string;
}

export interface PageNumberOptions {
  format?: string;
  position?: string;
  startPage?: number;
}

export interface ProtectOptions {
  userPassword?: string;
  ownerPassword?: string;
  permissions?: 'all' | 'print' | 'copy' | 'none';
}

export interface SignOptions {
  signatureImageId: string;
  position?: string;
  reason?: string;
  page?: number;
}

export interface RedactArea {
  page: number;
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface HtmlToPdfOptions {
  html: string;
  pageSize?: string;
  orientation?: 'portrait' | 'landscape';
  margins?: { top?: number; right?: number; bottom?: number; left?: number };
}

// ============================================================================
// API Client Class
// ============================================================================

class ApiClient {
  private baseUrl: string;
  private accessToken: string | null = null;

  constructor(baseUrl: string) {
    this.baseUrl = baseUrl;
  }

  // Set access token for authenticated requests
  setAccessToken(token: string | null): void {
    this.accessToken = token;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const url = `${this.baseUrl}${endpoint}`;

    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...options.headers,
    };

    if (this.accessToken) {
      (headers as Record<string, string>)['Authorization'] = `Bearer ${this.accessToken}`;
    }

    const response = await fetch(url, {
      ...options,
      headers,
      credentials: 'include',
    });

    return response.json();
  }

  // ==========================================================================
  // Health Check
  // ==========================================================================

  async healthCheck(): Promise<ApiResponse<{ status: string }>> {
    return this.request('/health');
  }

  // ==========================================================================
  // Authentication
  // ==========================================================================

  async register(email: string, password: string, name: string): Promise<ApiResponse<AuthResponse>> {
    return this.request('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password, name }),
    });
  }

  async login(email: string, password: string): Promise<ApiResponse<AuthResponse>> {
    return this.request('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
  }

  async logout(): Promise<ApiResponse<{ message: string }>> {
    return this.request('/auth/logout', {
      method: 'POST',
    });
  }

  async refreshToken(): Promise<ApiResponse<{ accessToken: string; expiresAt: string }>> {
    return this.request('/auth/refresh', {
      method: 'POST',
    });
  }

  async getCurrentUser(): Promise<ApiResponse<User>> {
    return this.request('/users/me');
  }

  async updatePassword(currentPassword: string, newPassword: string): Promise<ApiResponse<{ message: string }>> {
    return this.request('/users/me/password', {
      method: 'PATCH',
      body: JSON.stringify({ currentPassword, newPassword }),
    });
  }

  async getUsageStats(): Promise<ApiResponse<UsageStats>> {
    return this.request('/users/me/usage');
  }

  // ==========================================================================
  // File Management
  // ==========================================================================

  async uploadFile(file: File): Promise<ApiResponse<UploadedFile>> {
    const formData = new FormData();
    formData.append('file', file);

    const headers: HeadersInit = {};
    if (this.accessToken) {
      headers['Authorization'] = `Bearer ${this.accessToken}`;
    }

    const response = await fetch(`${this.baseUrl}/files/upload`, {
      method: 'POST',
      body: formData,
      headers,
      credentials: 'include',
    });

    return response.json();
  }

  async getFile(fileId: string): Promise<ApiResponse<UploadedFile>> {
    return this.request(`/files/${fileId}`);
  }

  async deleteFile(fileId: string): Promise<ApiResponse<void>> {
    return this.request(`/files/${fileId}`, {
      method: 'DELETE',
    });
  }

  getDownloadUrl(fileId: string): string {
    return `${this.baseUrl}/downloads/${fileId}`;
  }

  // ==========================================================================
  // Job Management
  // ==========================================================================

  async getJobStatus(jobId: string): Promise<ApiResponse<Job>> {
    return this.request(`/jobs/${jobId}`);
  }

  async getJobs(limit = 10, offset = 0): Promise<ApiResponse<{ jobs: Job[]; limit: number; offset: number }>> {
    return this.request(`/jobs?limit=${limit}&offset=${offset}`);
  }

  async cancelJob(jobId: string): Promise<ApiResponse<Job>> {
    return this.request(`/jobs/${jobId}`, {
      method: 'DELETE',
    });
  }

  // ==========================================================================
  // Phase 1: MVP Tools (6 tools)
  // ==========================================================================

  async mergePdfs(fileIds: string[], order?: number[]): Promise<ApiResponse<Job>> {
    return this.request('/tools/merge', {
      method: 'POST',
      body: JSON.stringify({ fileIds, order }),
    });
  }

  async splitPdf(
    fileId: string,
    mode: 'pages' | 'ranges' | 'every',
    pages?: string
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/split', {
      method: 'POST',
      body: JSON.stringify({ fileId, mode, pages }),
    });
  }

  async compressPdf(
    fileId: string,
    level: 'low' | 'medium' | 'high' = 'medium'
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/compress', {
      method: 'POST',
      body: JSON.stringify({ fileId, level }),
    });
  }

  async rotatePdf(
    fileId: string,
    angle: 90 | 180 | 270,
    pages: string = 'all'
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/rotate', {
      method: 'POST',
      body: JSON.stringify({ fileId, angle, pages }),
    });
  }

  async pdfToImage(
    fileId: string,
    format: 'jpg' | 'png' = 'jpg',
    dpi: number = 150
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/pdf-to-image', {
      method: 'POST',
      body: JSON.stringify({ fileId, format, dpi }),
    });
  }

  async imageToPdf(
    fileIds: string[],
    pageSize: 'a4' | 'letter' | 'original' | 'fit' = 'a4',
    orientation: 'portrait' | 'landscape' = 'portrait'
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/image-to-pdf', {
      method: 'POST',
      body: JSON.stringify({ fileIds, pageSize, orientation }),
    });
  }

  // ==========================================================================
  // Phase 2: Office Conversion (6 tools)
  // ==========================================================================

  async wordToPdf(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/word-to-pdf', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  async excelToPdf(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/excel-to-pdf', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  async powerpointToPdf(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/powerpoint-to-pdf', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  async pdfToWord(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/pdf-to-word', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  async pdfToExcel(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/pdf-to-excel', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  async pdfToPowerpoint(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/pdf-to-powerpoint', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  // ==========================================================================
  // Phase 3: Editing & Organization (4 tools)
  // ==========================================================================

  async addWatermark(fileId: string, options: WatermarkOptions): Promise<ApiResponse<Job>> {
    return this.request('/tools/watermark', {
      method: 'POST',
      body: JSON.stringify({ fileId, ...options }),
    });
  }

  async addPageNumbers(fileId: string, options: PageNumberOptions = {}): Promise<ApiResponse<Job>> {
    return this.request('/tools/page-numbers', {
      method: 'POST',
      body: JSON.stringify({ fileId, ...options }),
    });
  }

  async organizePdf(
    fileId: string,
    order?: number[],
    deletedPages?: number[]
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/organize', {
      method: 'POST',
      body: JSON.stringify({ fileId, order, deletedPages }),
    });
  }

  async cropPdf(
    fileId: string,
    margins: { top?: number; left?: number; bottom?: number; right?: number },
    pages: string = 'all'
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/crop', {
      method: 'POST',
      body: JSON.stringify({ fileId, ...margins, pages }),
    });
  }

  async editPdf(
    fileId: string,
    annotations: Array<{
      type: 'text' | 'image' | 'rectangle' | 'circle' | 'freehand';
      page: number;
      x: number;
      y: number;
      width?: number;
      height?: number;
      content?: string;
      color?: string;
      fontSize?: number;
      points?: { x: number; y: number }[];
    }>
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/edit', {
      method: 'POST',
      body: JSON.stringify({ fileId, annotations }),
    });
  }

  // ==========================================================================
  // Phase 4: Security (4 tools)
  // ==========================================================================

  async protectPdf(fileId: string, options: ProtectOptions): Promise<ApiResponse<Job>> {
    return this.request('/tools/protect', {
      method: 'POST',
      body: JSON.stringify({ fileId, ...options }),
    });
  }

  async unlockPdf(fileId: string, password: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/unlock', {
      method: 'POST',
      body: JSON.stringify({ fileId, password }),
    });
  }

  async signPdf(fileId: string, options: SignOptions): Promise<ApiResponse<Job>> {
    return this.request('/tools/sign', {
      method: 'POST',
      body: JSON.stringify({ fileId, ...options }),
    });
  }

  async redactPdf(fileId: string, areas: RedactArea[]): Promise<ApiResponse<Job>> {
    return this.request('/tools/redact', {
      method: 'POST',
      body: JSON.stringify({ fileId, areas }),
    });
  }

  // ==========================================================================
  // Phase 5: Advanced (5 tools)
  // ==========================================================================

  async ocrPdf(fileId: string, language: string = 'por'): Promise<ApiResponse<Job>> {
    return this.request('/tools/ocr', {
      method: 'POST',
      body: JSON.stringify({ fileId, language }),
    });
  }

  async pdfToPdfa(fileId: string, version: string = '2b'): Promise<ApiResponse<Job>> {
    return this.request('/tools/pdfa', {
      method: 'POST',
      body: JSON.stringify({ fileId, version }),
    });
  }

  async repairPdf(fileId: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/repair', {
      method: 'POST',
      body: JSON.stringify({ fileId }),
    });
  }

  async comparePdf(fileId1: string, fileId2: string): Promise<ApiResponse<Job>> {
    return this.request('/tools/compare', {
      method: 'POST',
      body: JSON.stringify({ fileId1, fileId2 }),
    });
  }

  async htmlToPdf(
    content: string,
    options?: { pageSize?: string; orientation?: 'portrait' | 'landscape' }
  ): Promise<ApiResponse<Job>> {
    return this.request('/tools/html-to-pdf', {
      method: 'POST',
      body: JSON.stringify({ html: content, ...options }),
    });
  }

  // ==========================================================================
  // Payments (ASAAS)
  // ==========================================================================

  async createCheckout(
    plan: 'premium',
    billingType: 'monthly' | 'yearly',
    cpfCnpj?: string
  ): Promise<ApiResponse<{ checkoutUrl: string; expiresAt: string }>> {
    return this.request('/payments/checkout', {
      method: 'POST',
      body: JSON.stringify({ plan, billingType, cpfCnpj }),
    });
  }

  async getSubscription(): Promise<ApiResponse<Subscription>> {
    return this.request('/payments/subscription');
  }

  async cancelSubscription(): Promise<ApiResponse<{ message: string }>> {
    return this.request('/payments/subscription', {
      method: 'DELETE',
    });
  }

  // ==========================================================================
  // Admin API Endpoints
  // ==========================================================================

  // Admin Overview
  async getAdminMetricsOverview(): Promise<ApiResponse<AdminMetricsOverview>> {
    return this.request('/admin/metrics/overview');
  }

  // Admin Users
  async getAdminUsers(params?: {
    page?: number;
    pageSize?: number;
    search?: string;
    plan?: 'free' | 'premium';
    status?: 'active' | 'inactive';
  }): Promise<ApiResponse<PaginatedResponse<AdminUser>>> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.pageSize) searchParams.set('pageSize', params.pageSize.toString());
    if (params?.search) searchParams.set('search', params.search);
    if (params?.plan) searchParams.set('plan', params.plan);
    if (params?.status) searchParams.set('status', params.status);

    const query = searchParams.toString();
    return this.request(`/admin/users${query ? `?${query}` : ''}`);
  }

  async getAdminUser(userId: string): Promise<ApiResponse<AdminUser>> {
    return this.request(`/admin/users/${userId}`);
  }

  async updateAdminUserPlan(userId: string, plan: 'free' | 'premium'): Promise<ApiResponse<AdminUser>> {
    return this.request(`/admin/users/${userId}/plan`, {
      method: 'PATCH',
      body: JSON.stringify({ plan }),
    });
  }

  async updateAdminUserStatus(userId: string, status: 'active' | 'inactive'): Promise<ApiResponse<AdminUser>> {
    return this.request(`/admin/users/${userId}/status`, {
      method: 'PATCH',
      body: JSON.stringify({ status }),
    });
  }

  // Admin Revenue
  async getAdminRevenue(period?: '6m' | '12m' | 'all'): Promise<ApiResponse<AdminRevenueData>> {
    const query = period ? `?period=${period}` : '';
    return this.request(`/admin/revenue${query}`);
  }

  // Admin Payments
  async getAdminPayments(params?: {
    page?: number;
    pageSize?: number;
    search?: string;
    status?: 'confirmed' | 'pending' | 'failed' | 'refunded';
    method?: 'pix' | 'credit_card' | 'boleto';
  }): Promise<ApiResponse<PaginatedResponse<AdminPayment>>> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.pageSize) searchParams.set('pageSize', params.pageSize.toString());
    if (params?.search) searchParams.set('search', params.search);
    if (params?.status) searchParams.set('status', params.status);
    if (params?.method) searchParams.set('method', params.method);

    const query = searchParams.toString();
    return this.request(`/admin/payments${query ? `?${query}` : ''}`);
  }

  async retryAdminPayment(paymentId: string): Promise<ApiResponse<AdminPayment>> {
    return this.request(`/admin/payments/${paymentId}/retry`, {
      method: 'POST',
    });
  }

  // Admin Subscriptions
  async getAdminSubscriptions(params?: {
    page?: number;
    pageSize?: number;
    search?: string;
    status?: 'active' | 'canceled' | 'past_due' | 'trialing';
    billingCycle?: 'monthly' | 'yearly';
  }): Promise<ApiResponse<PaginatedResponse<AdminSubscription>>> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.pageSize) searchParams.set('pageSize', params.pageSize.toString());
    if (params?.search) searchParams.set('search', params.search);
    if (params?.status) searchParams.set('status', params.status);
    if (params?.billingCycle) searchParams.set('billingCycle', params.billingCycle);

    const query = searchParams.toString();
    return this.request(`/admin/subscriptions${query ? `?${query}` : ''}`);
  }

  // Admin Usage
  async getAdminUsage(period?: '7d' | '30d' | '90d'): Promise<ApiResponse<AdminUsageData>> {
    const query = period ? `?period=${period}` : '';
    return this.request(`/admin/usage${query}`);
  }

  // Admin Audit Logs
  async getAdminAuditLogs(params?: {
    page?: number;
    pageSize?: number;
    search?: string;
    action?: string;
    severity?: 'info' | 'warning' | 'critical';
  }): Promise<ApiResponse<PaginatedResponse<AdminAuditLog>>> {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.pageSize) searchParams.set('pageSize', params.pageSize.toString());
    if (params?.search) searchParams.set('search', params.search);
    if (params?.action) searchParams.set('action', params.action);
    if (params?.severity) searchParams.set('severity', params.severity);

    const query = searchParams.toString();
    return this.request(`/admin/audit${query ? `?${query}` : ''}`);
  }
}

// Export singleton instance
export const api = new ApiClient(API_URL);
