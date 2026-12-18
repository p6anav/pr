import { Component, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { AuthService } from '../../core/auth/auth.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  template: `
    <div style="max-width:380px;margin:80px auto;padding:24px;background:#fff;border:1px solid #E2E8F0;border-radius:8px">
      <h1 style="margin:0 0 6px;font-size:22px">ProjectSphere</h1>
      <p style="color:#64748B;margin:0 0 20px;font-size:14px">Sign in to your workspace</p>
      <form [formGroup]="form" (ngSubmit)="submit()">
        <label>Email</label>
        <input formControlName="email" type="email" autocomplete="email" />
        <div class="error" *ngIf="form.controls.email.touched && form.controls.email.invalid">
          @if (form.controls.email.errors?.['required']) { Email is required. }
          @if (form.controls.email.errors?.['email']) { Enter a valid email. }
        </div>
        <label>Password</label>
        <input formControlName="password" type="password" autocomplete="current-password" />
        <div class="error" *ngIf="form.controls.password.touched && form.controls.password.invalid">
          @if (form.controls.password.errors?.['required']) { Password is required. }
          @if (form.controls.password.errors?.['minlength']) { Min 6 characters. }
        </div>
        <div class="error" *ngIf="serverError()">{{ serverError() }}</div>
        <button class="btn" style="margin-top:16px;width:100%" [disabled]="form.invalid || loading()">
          {{ loading() ? 'Signing in…' : 'Sign in' }}
        </button>
      </form>
    </div>
  `,
})
export class LoginComponent {
  form = this.fb.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(6)]],
  });
  loading = signal(false);
  serverError = signal<string | null>(null);

  constructor(private fb: FormBuilder, private auth: AuthService, private router: Router) {}

  submit() {
    if (this.form.invalid) return;
    this.loading.set(true);
    this.serverError.set(null);
    const { email, password } = this.form.value;
    this.auth.login(email!, password!).subscribe({
      next: () => {
        this.loading.set(false);
        const u = this.auth.user();
        if (u?.role === 'super_admin') this.router.navigateByUrl('/admin/tenants');
        else this.router.navigateByUrl('/app/dashboard');
      },
      error: err => {
        this.loading.set(false);
        this.serverError.set(err?.error?.error?.message || 'Login failed');
      },
    });
  }
}
