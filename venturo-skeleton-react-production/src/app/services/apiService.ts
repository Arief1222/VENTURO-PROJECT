// src/app/services/apiService.ts
import axios, {
  AxiosInstance,
  AxiosResponse,
  InternalAxiosRequestConfig,
  AxiosRequestConfig,
} from 'axios';
import { storageService } from './storageService';

/**
 * API Service
 * HTTP client with automatic token injection, refresh logic, and 401 handling
 */

export interface ApiResponse<T = any> {
  data: T;
  message?: string;
  status?: number;
}

class ApiService {
  private api: AxiosInstance;
  private apiUrl: string;
  private isRefreshing = false;
  private refreshSubscribers: ((token: string) => void)[] = [];

  constructor() {
    this.apiUrl = import.meta.env.VITE_API_URL || 'http://localhost:3001';

    this.api = axios.create({
      baseURL: this.apiUrl,
      timeout: 30000,
      // ❌ JANGAN set Content-Type global di sini
      // headers: { 'Content-Type': 'application/json' },
    });

    this.setupInterceptors();
  }

  private setupInterceptors() {
    this.api.interceptors.request.use(
      (config) => {
        const token = storageService.get<string>('token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => Promise.reject(error),
    );

    this.api.interceptors.response.use(
      (response) => response,
      async (error) => {
        const originalRequest =
          error.config as InternalAxiosRequestConfig & { _retry?: boolean };

        if (error.response?.status === 401 && !originalRequest._retry) {
          const refreshToken = storageService.get<string>('refresh_token');

          if (!refreshToken || originalRequest._retry) {
            this.handleAuthFailure();
            return Promise.reject(error);
          }

          if (this.isRefreshing) {
            return new Promise((resolve) => {
              this.refreshSubscribers.push((token: string) => {
                originalRequest.headers.Authorization = `Bearer ${token}`;
                resolve(this.api(originalRequest));
              });
            });
          }

          originalRequest._retry = true;
          this.isRefreshing = true;

          try {
            const response = await axios.post(`${this.apiUrl}/core/v1/refresh`, {
              refresh_token: refreshToken,
            });

            const { token: newToken, refresh_token: newRefreshToken } =
              response.data.data;

            storageService.set('token', newToken);
            if (newRefreshToken) {
              storageService.set('refresh_token', newRefreshToken);
            }

            this.refreshSubscribers.forEach((cb) => cb(newToken));
            this.refreshSubscribers = [];

            originalRequest.headers.Authorization = `Bearer ${newToken}`;
            return this.api(originalRequest);
          } catch (refreshError) {
            this.handleAuthFailure();
            return Promise.reject(refreshError);
          } finally {
            this.isRefreshing = false;
          }
        }

        return Promise.reject(error);
      },
    );
  }

  private handleAuthFailure(): void {
    storageService.remove('token');
    storageService.remove('refresh_token');

    const currentPath = window.location.pathname;
    const isAuthPage = currentPath.includes('/auth/');

    if (!isAuthPage) {
      window.location.href = '/auth/auth1/login';
    }
  }

  private buildUrl(url: string): string {
    const fullUrl =
      url.startsWith('http://') || url.startsWith('https://')
        ? url
        : `${this.apiUrl}${url}`;

    const [path, query] = fullUrl.split('?');
    const cleanPath = path.replace(/\/$/, '');
    return query ? `${cleanPath}?${query}` : cleanPath;
  }

  /** GET request with automatic query param filtering */
  async get<T = any>(
    url: string,
    params: Record<string, any> = {},
  ): Promise<AxiosResponse<T>> {
    const queryParams = Object.fromEntries(
      Object.entries(params).filter(
        ([, value]) => value !== undefined && value !== null && value !== '',
      ),
    );

    return this.api.get<T>(this.buildUrl(url), { params: queryParams });
  }

  /** POST request – auto bedain JSON vs FormData */
  async post<T = any>(
    url: string,
    payloads: any = {},
    config: AxiosRequestConfig = {},
  ): Promise<AxiosResponse<T>> {
    const isFormData =
      typeof FormData !== 'undefined' && payloads instanceof FormData;

    const finalConfig: AxiosRequestConfig = {
      ...config,
      headers: {
        ...(config.headers || {}),
        // ❗ Kalau BUKAN FormData → pakai JSON
        ...(isFormData ? {} : { 'Content-Type': 'application/json' }),
      },
    };

    return this.api.post<T>(this.buildUrl(url), payloads, finalConfig);
  }

  /** POST with URL-encoded form data */
  async postForm<T = any>(
    url: string,
    payloads: Record<string, any> = {},
  ): Promise<AxiosResponse<T>> {
    const formData = new URLSearchParams();

    Object.entries(payloads).forEach(([key, value]) => {
      if (value !== undefined && value !== null) {
        formData.append(key, String(value));
      }
    });

    return this.api.post<T>(this.buildUrl(url), formData.toString(), {
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded',
      },
    });
  }

  /** PUT request with JSON body */
  async put<T = any>(
    url: string,
    payloads: any = {},
    config: AxiosRequestConfig = {},
  ): Promise<AxiosResponse<T>> {
    const finalConfig: AxiosRequestConfig = {
      ...config,
      headers: {
        ...(config.headers || {}),
        'Content-Type': 'application/json',
      },
    };

    return this.api.put<T>(this.buildUrl(url), payloads, finalConfig);
  }

  /** PATCH request with JSON body */
  async patch<T = any>(
    url: string,
    payloads: any = {},
    config: AxiosRequestConfig = {},
  ): Promise<AxiosResponse<T>> {
    const finalConfig: AxiosRequestConfig = {
      ...config,
      headers: {
        ...(config.headers || {}),
        'Content-Type': 'application/json',
      },
    };

    return this.api.patch<T>(this.buildUrl(url), payloads, finalConfig);
  }

  /** DELETE request */
  async delete<T = any>(
    url: string,
    config: AxiosRequestConfig = {},
  ): Promise<AxiosResponse<T>> {
    return this.api.delete<T>(this.buildUrl(url), config);
  }
}

export const apiService = new ApiService();
export default apiService;
