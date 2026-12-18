import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable, map } from 'rxjs';

export interface Page<T> { items: T[]; total: number; page: number; page_size: number; }

@Injectable({ providedIn: 'root' })
export class ApiService {
  constructor(private http: HttpClient) {}

  list<T>(path: string, params: Record<string, any> = {}): Observable<Page<T>> {
    let p = new HttpParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '') p = p.set(k, String(v));
    });
    return this.http.get<{ data: Page<T> }>(`/api${path}`, { params: p }).pipe(map(r => r.data));
  }
  get<T>(path: string): Observable<T> {
    return this.http.get<{ data: T }>(`/api${path}`).pipe(map(r => r.data));
  }
  post<T>(path: string, body: any): Observable<T> {
    return this.http.post<{ data: T }>(`/api${path}`, body).pipe(map(r => r.data));
  }
  patch<T>(path: string, body: any): Observable<T> {
    return this.http.patch<{ data: T }>(`/api${path}`, body).pipe(map(r => r.data));
  }
  delete(path: string) { return this.http.delete(`/api${path}`); }
  download(path: string): Observable<Blob> {
    return this.http.get(`/api${path}`, { responseType: 'blob' });
  }
  upload<T>(path: string, file: File): Observable<T> {
    const fd = new FormData();
    fd.append('file', file);
    return this.http.post<{ data: T }>(`/api${path}`, fd).pipe(map(r => r.data));
  }
}
