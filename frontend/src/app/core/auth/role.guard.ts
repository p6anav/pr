import { CanActivateFn, Router } from '@angular/router';
import { inject } from '@angular/core';
import { AuthService } from './auth.service';

export const roleGuard = (roles: string[]): CanActivateFn => () => {
  const auth = inject(AuthService);
  const router = inject(Router);
  if (!auth.isLoggedIn()) return router.createUrlTree(['/login']);
  if (!auth.hasRole(roles)) {
    const u = auth.user();
    if (u?.role === 'super_admin') return router.createUrlTree(['/admin/tenants']);
    return router.createUrlTree(['/app/dashboard']);
  }
  return true;
};
