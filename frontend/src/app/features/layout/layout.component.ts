import { Component, computed } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '../../core/auth/auth.service';

@Component({
  selector: 'app-layout',
  standalone: true,
  imports: [CommonModule, RouterLink, RouterLinkActive, RouterOutlet],
  template: `
    <div class="layout">
      <aside class="sidebar">
        <h3>ProjectSphere</h3>
        @if (isSuperAdmin()) {
          <a routerLink="/admin/tenants" routerLinkActive="active">Tenants</a>
        } @else {
          <a routerLink="/app/dashboard" routerLinkActive="active">Dashboard</a>
          <a routerLink="/app/projects" routerLinkActive="active">Projects</a>
          <a routerLink="/app/tasks" routerLinkActive="active">Tasks</a>
          @if (canManage()) {
            <a routerLink="/app/users" routerLinkActive="active">Users</a>
            <a routerLink="/app/organization" routerLinkActive="active">Organization</a>
          }
          <a routerLink="/app/notifications" routerLinkActive="active">Notifications</a>
          @if (canSeeAudit()) {
            <a routerLink="/app/audit" routerLinkActive="active">Audit Logs</a>
          }
        }
        <div class="meta">
          <div>{{ user()?.full_name }}</div>
          <div style="font-size:12px;color:#64748B">{{ user()?.role }}</div>
          <button class="btn secondary" style="margin-top:8px;width:100%" (click)="auth.logout()">Logout</button>
        </div>
      </aside>
      <main class="main"><router-outlet /></main>
    </div>
  `,
})
export class LayoutComponent {
  user = computed(() => this.auth.user());
  isSuperAdmin = computed(() => this.user()?.role === 'super_admin');
  canManage = computed(() => this.user()?.role === 'org_admin');
  canSeeAudit = computed(() => ['org_admin', 'project_manager'].includes(this.user()?.role || ''));
  constructor(public auth: AuthService) {}
}
