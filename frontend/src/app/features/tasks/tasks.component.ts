import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule, ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { ApiService } from '../../core/api/api.service';
import { AuthService } from '../../core/auth/auth.service';
import { DataTableComponent, Column } from '../../shared/data-table.component';
import { ToastService } from '../../core/toast.service';

interface Task { id: number; title: string; status: string; priority: string; project_id: number; due_date?: string; }
interface Project { id: number; name: string; }
interface User { id: number; full_name: string; }

@Component({
  selector: 'app-tasks',
  standalone: true,
  imports: [CommonModule, FormsModule, ReactiveFormsModule, RouterLink, DataTableComponent],
  template: `
    <div class="topbar"><h2>Tasks</h2>
      @if (canCreate()) { <button class="btn" (click)="showCreate.set(!showCreate())">+ New Task</button> }
    </div>
    @if (showCreate()) {
      <div class="card" style="margin-bottom:16px;max-width:600px">
        <h3 style="margin-top:0">New Task</h3>
        <form [formGroup]="form" (ngSubmit)="create()">
          <label>Project</label>
          <select formControlName="project_id">
            <option value="">Select project…</option>
            @for (p of projects(); track p.id) { <option [value]="p.id">{{ p.name }}</option> }
          </select>
          <label>Title</label><input formControlName="title" />
          <label>Description</label><textarea formControlName="description"></textarea>
          <label>Priority</label>
          <select formControlName="priority"><option>low</option><option>medium</option><option>high</option></select>
          <label>Assignee</label>
          <select formControlName="assignee_id">
            <option value="">Unassigned</option>
            @for (u of users(); track u.id) { <option [value]="u.id">{{ u.full_name }}</option> }
          </select>
          <label>Due date</label><input formControlName="due_date" type="date" />
          <div class="row" style="margin-top:16px">
            <button class="btn" [disabled]="form.invalid">Create</button>
            <button class="btn secondary" type="button" (click)="showCreate.set(false)">Cancel</button>
          </div>
        </form>
      </div>
    }
    <div class="row" style="margin-bottom:12px">
      <select [ngModel]="status()" (ngModelChange)="onStatus($event)" style="max-width:180px">
        <option value="">All status</option><option value="todo">To do</option>
        <option value="in_progress">In progress</option><option value="done">Done</option>
      </select>
    </div>
    @if (loading()) { <div class="empty">Loading…</div> }
    @else if (page().items.length === 0) { <div class="empty">No tasks.</div> }
    @else {
      <table>
        <thead>
          <tr>
            <th>Title</th><th>Status</th><th>Priority</th><th>Due</th><th>Update</th>
          </tr>
        </thead>
        <tbody>
          @for (t of page().items; track t.id) {
            <tr>
              <td><a [routerLink]="['/app/tasks', t.id]">{{ t.title }}</a></td>
              <td><span class="badge" [ngClass]="t.status">{{ t.status }}</span></td>
              <td><span class="badge" [ngClass]="t.priority">{{ t.priority }}</span></td>
              <td>{{ t.due_date || '—' }}</td>
              <td>
                <select [ngModel]="t.status" (ngModelChange)="updateStatus(t, $event)" style="width:auto">
                  <option value="todo">todo</option>
                  <option value="in_progress">in_progress</option>
                  <option value="done">done</option>
                </select>
              </td>
            </tr>
          }
        </tbody>
      </table>
      @if (page().total > page().page_size) {
        <div class="row" style="justify-content:space-between;margin-top:12px;font-size:13px">
          <span>Total {{ page().total }}</span>
          <div class="row">
            <button class="btn secondary" [disabled]="page().page === 1" (click)="onPage(page().page - 1)">Prev</button>
            <button class="btn secondary" [disabled]="page().page * page().page_size >= page().total" (click)="onPage(page().page + 1)">Next</button>
          </div>
        </div>
      }
    }
  `,
})
export class TasksComponent implements OnInit {
  page = signal({ items: [] as Task[], total: 0, page: 1, page_size: 20 });
  loading = signal(true);
  showCreate = signal(false);
  q = signal('');
  status = signal('');
  projects = signal<Project[]>([]);
  users = signal<User[]>([]);

  form = this.fb.group({
    project_id: ['', Validators.required],
    title: ['', Validators.required],
    description: [''],
    priority: ['medium'],
    assignee_id: [''],
    due_date: [''],
  });

  canCreate = () => this.auth.hasRole(['org_admin', 'project_manager']);

  constructor(private fb: FormBuilder, private api: ApiService, public auth: AuthService, private toast: ToastService) {}
  ngOnInit() {
    this.load();
    this.api.list<Project>('/projects', { page_size: 100 }).subscribe(r => this.projects.set(r.items));
    this.api.list<User>('/users', { page_size: 100 }).subscribe(r => this.users.set(r.items));
  }

  load() {
    this.loading.set(true);
    this.api.list<Task>('/tasks', { q: this.q(), status: this.status(), page: this.page().page, page_size: this.page().page_size }).subscribe({
      next: p => { this.page.set(p); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
  onStatus(v: string) { this.status.set(v); this.page.update(p => ({ ...p, page: 1 })); this.load(); }
  onPage(p: number) { this.page.update(x => ({ ...x, page: p })); this.load(); }
  updateStatus(t: Task, status: string) {
    this.api.patch(`/tasks/${t.id}`, { status }).subscribe(() => this.load());
  }
  create() {
    const v = this.form.value;
    const body: any = {
      project_id: Number(v.project_id),
      title: v.title,
      description: v.description || '',
      priority: v.priority,
    };
    if (v.assignee_id) body.assignee_id = Number(v.assignee_id);
    if (v.due_date) body.due_date = v.due_date;
    this.api.post('/tasks', body).subscribe({
      next: () => { this.toast.show('Task created'); this.form.reset({ priority: 'medium' }); this.showCreate.set(false); this.load(); },
    });
  }
}
