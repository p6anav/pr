import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { ApiService } from '../../core/api/api.service';
import { DataTableComponent, Column } from '../../shared/data-table.component';
import { ToastService } from '../../core/toast.service';

interface UserRow { id: number; email: string; full_name: string; role: string; }

@Component({
  selector: 'app-users',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, DataTableComponent],
  template: `
    <div class="topbar"><h2>Users</h2>
      <button class="btn" (click)="showCreate.set(!showCreate())">+ New User</button>
    </div>
    @if (showCreate()) {
      <div class="card" style="margin-bottom:16px;max-width:600px">
        <h3 style="margin-top:0">Create User</h3>
        <form [formGroup]="form" (ngSubmit)="create()">
          <label>Email</label><input formControlName="email" type="email" />
          <label>Full name</label><input formControlName="full_name" />
          <label>Password</label><input formControlName="password" type="password" />
          <label>Role</label>
          <select formControlName="role">
            <option value="org_admin">org_admin</option>
            <option value="project_manager">project_manager</option>
            <option value="team_member">team_member</option>
          </select>
          <div class="row" style="margin-top:16px">
            <button class="btn" [disabled]="form.invalid">Create</button>
            <button class="btn secondary" type="button" (click)="showCreate.set(false)">Cancel</button>
          </div>
        </form>
      </div>
    }
    <app-data-table
      [columns]="cols"
      [rows]="page().items"
      [loading]="loading()"
      [total]="page().total"
      [page]="page().page"
      [pageSize]="page().page_size"
      [query]="q()"
      emptyMessage="No users yet."
      (queryChange)="onSearch($event)"
      (pageChange)="onPage($event)"
    />
  `,
})
export class UsersComponent implements OnInit {
  cols: Column[] = [
    { key: 'full_name', label: 'Name' },
    { key: 'email', label: 'Email' },
    { key: 'role', label: 'Role', type: 'badge' },
  ];
  page = signal({ items: [] as UserRow[], total: 0, page: 1, page_size: 20 });
  loading = signal(true);
  showCreate = signal(false);
  q = signal('');
  form = this.fb.group({
    email: ['', [Validators.required, Validators.email]],
    full_name: ['', Validators.required],
    password: ['', [Validators.required, Validators.minLength(8)]],
    role: ['team_member', Validators.required],
  });
  constructor(private fb: FormBuilder, private api: ApiService, private toast: ToastService) {}
  ngOnInit() { this.load(); }
  load() {
    this.loading.set(true);
    this.api.list<UserRow>('/users', { q: this.q(), page: this.page().page, page_size: this.page().page_size }).subscribe({
      next: p => { this.page.set(p); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
  onSearch(v: string) { this.q.set(v); this.page.update(p => ({ ...p, page: 1 })); this.load(); }
  onPage(p: number) { this.page.update(x => ({ ...x, page: p })); this.load(); }
  create() {
    this.api.post('/users', this.form.value).subscribe({
      next: () => { this.toast.show('User created'); this.form.reset({ role: 'team_member' }); this.showCreate.set(false); this.load(); },
    });
  }
}
