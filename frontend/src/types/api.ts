export interface ApiFieldError {
  field: string;
  message: string;
}

export interface PageMeta {
  page: number;
  pageSize: number;
  [key: string]: unknown;
}

export interface ApiResponse<T> {
  status: number;
  code: string;
  message: string;
  data?: T;
  meta?: PageMeta;
  errors?: ApiFieldError[];
  traceId: string;
}
