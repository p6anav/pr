import { Injectable, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { tap } from 'rxjs';

export interface User { id: number; email: string; full_name: string; role: string; tenant_id: number; }
interface LoginResp { data: { token: string; user: User; }; }

const TOKEN_KEY = 'ps_token';
const USER_KEY = 'ps_user';

@Injectable({ providedIn: 'root' })
export class AuthService {
  user = signal<User | null>(this.readUser());
  constructor(private http: HttpClient, private router: Router) {}

  login(email: string, password: string) {
    return this.http.post<LoginResp>('/api/auth/login', { email, password }).pipe(
      tap(res => {
        const token = res.data.token;
        const user = res.data.user;
        localStorage.setItem(TOKEN_KEY, token);
        localStorage.setItem(USER_KEY, JSON.stringify(user));
        this.user.set(user);
      })
    );
  }
  logout() {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
    this.user.set(null);
    this.router.navigateByUrl('/login');
  }
  token() { return localStorage.getItem(TOKEN_KEY); }
  isLoggedIn() { return !!this.token(); }
  hasRole(roles: string[]) { const u = this.user(); return !!u && roles.includes(u.role); }
  private readUser(): User | null { const raw = localStorage.getItem(USER_KEY); return raw ? JSON.parse(raw) : null; }
}
