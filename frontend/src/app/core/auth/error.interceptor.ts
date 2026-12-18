import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, throwError } from 'rxjs';
import { AuthService } from './auth.service';
import { ToastService } from '../toast.service';

export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);
  const toast = inject(ToastService);
  return next(req).pipe(
    catchError(err => {
      const msg = err?.error?.error?.message || err?.message || 'Request failed';
      if (err.status === 401) auth.logout();
      else toast.show(msg, 'error');
      return throwError(() => err);
    })
  );
};
