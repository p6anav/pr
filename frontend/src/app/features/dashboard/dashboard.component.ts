import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ApiService } from '../../core/api/api.service';
import { StatusBadgeComponent } from '../../shared/status-badge.component';

interface Stats {
  projects_total: number; projects_active: number;
  tasks_total: number; tasks_todo: number; tasks_in_progress: number; tasks_done: number; tasks_overdue: number;
  recent_tasks: any[];
}

@Component({
  selector: 'app-dashboard',
  standalone: true,
  imports: [CommonModule, StatusBadgeComponent],
  template: `
    <div class="topbar"><h2>Dashboard</h2></div>
    @if (loading()) { <div class="empty">Loading…</div> }
    @else {
      <div class="grid">
        <div class="stat"><div class="value">{{ s().projects_total }}</div><div class="label">Projects</div></div>
        <div class="stat"><div class="value">{{ s().projects_active }}</div><div class="label">Active projects</div></div>
        <div class="stat"><div class="value">{{ s().tasks_total }}</div><div class="label">Tasks</div></div>
        <div class="stat"><div class="value">{{ s().tasks_todo }}</div><div class="label">To do</div></div>
        <div class="stat"><div class="value">{{ s().tasks_in_progress }}</div><div class="label">In progress</div></div>
        <div class="stat"><div class="value">{{ s().tasks_done }}</div><div class="label">Done</div></div>
        <div class="stat"><div class="value" style="color:#B91C1C">{{ s().tasks_overdue }}</div><div class="label">Overdue</div></div>
      </div>
      <h3 style="margin-top:24px">Recent tasks</h3>
      @if (s().recent_tasks.length === 0) { <div class="empty">No tasks yet.</div> }
      @else {
        <table>
          <thead><tr><th>Title</th><th>Status</th><th>Priority</th></tr></thead>
          <tbody>
            @for (t of s().recent_tasks; track t.id) {
              <tr>
                <td>{{ t.title }}</td>
                <td><app-status-badge [value]="t.status" /></td>
                <td><app-status-badge [value]="t.priority" /></td>
              </tr>
            }
          </tbody>
        </table>
      }
    }
  `,
})
export class DashboardComponent implements OnInit {
  s = signal<Stats>({ projects_total: 0, projects_active: 0, tasks_total: 0, tasks_todo: 0, tasks_in_progress: 0, tasks_done: 0, tasks_overdue: 0, recent_tasks: [] });
  loading = signal(true);
  constructor(private api: ApiService) {}
  ngOnInit() {
    this.api.get<Stats>('/dashboard').subscribe({
      next: s => { this.s.set(s); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
}
