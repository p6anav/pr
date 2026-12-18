import { TestBed } from '@angular/core/testing';
import { HttpClientTestingModule, HttpTestingController } from '@angular/common/http/testing';
import { RouterTestingModule } from '@angular/router/testing';
import { AuthService } from './auth.service';

describe('AuthService', () => {
  let svc: AuthService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [HttpClientTestingModule, RouterTestingModule],
      providers: [AuthService],
    });
    svc = TestBed.inject(AuthService);
    http = TestBed.inject(HttpTestingController);
    localStorage.clear();
  });

  it('stores token and user on login', () => {
    svc.login('a@b.c', 'pw').subscribe();
    const req = http.expectOne('/api/auth/login');
    req.flush({ data: { token: 'tok', user: { id: 1, email: 'a@b.c', full_name: 'A', role: 'org_admin', tenant_id: 1 } } });
    expect(svc.token()).toBe('tok');
    expect(svc.user()?.role).toBe('org_admin');
    expect(svc.hasRole(['org_admin'])).toBe(true);
  });
});
