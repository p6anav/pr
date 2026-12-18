import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { RouterTestingModule } from '@angular/router/testing';
import { HttpClientTestingModule } from '@angular/common/http/testing';
import { roleGuard } from './role.guard';
import { AuthService } from './auth.service';
import { signal } from '@angular/core';

describe('roleGuard', () => {
  it('redirects logged-out user to /login', () => {
    TestBed.configureTestingModule({
      imports: [RouterTestingModule, HttpClientTestingModule],
      providers: [AuthService],
    });
    const auth = TestBed.inject(AuthService);
    auth.user.set(null);
    const router = TestBed.inject(Router);
    const result = TestBed.runInInjectionContext(() => roleGuard(['org_admin'])({} as any, {} as any));
    expect(result).toEqual(router.createUrlTree(['/login']));
  });

  it('allows org_admin to tenant area', () => {
    TestBed.configureTestingModule({
      imports: [RouterTestingModule, HttpClientTestingModule],
      providers: [AuthService],
    });
    const auth = TestBed.inject(AuthService);
    localStorage.setItem('ps_token', 'x');
    auth.user.set({ id: 1, email: 'a@b.c', full_name: 'A', role: 'org_admin', tenant_id: 1 });
    const result = TestBed.runInInjectionContext(() => roleGuard(['org_admin'])({} as any, {} as any));
    expect(result).toBeTrue();
  });
});
