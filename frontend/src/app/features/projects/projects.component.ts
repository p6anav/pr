import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { ApiService } from '../../core/api/api.service';
import { AuthService } from '../../core/auth/auth.service';
import { DataTableComponent, Column } from '../../shared/data-table.component';
import { ToastService } from '../../core/toast.service';

interface Project { id: number; name: string; description: string; status: string; priority: string; }

@Component({
  selector: 'app-projects',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, DataTableComponent],
  template: `
    <div class="topbar"><h2>Projects</h2>
      @if (canCreate()) { <button class="btn" (click)="showCreate.set(!showCreate())">+ New Project</button> }
    </div>
    @if (showCreate()) {
      <div class="card" style="margin-bottom:16px;max-width:600px">
        <h3 style="margin-top:0">New Project</h3>
        <form [formGroup]="form" (ngSubmit)="create()">
          <label>Name</label><input formControlName="name" />
          <label>Description</label><textarea formControlName="description"></textarea>
          <label>Priority</label>
          <select formControlName="priority"><option>low</option><option>medium</option><option>high</option></select>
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
      [sortBy]="sortBy()"
      [sortOrder]="sortOrder()"
      emptyMessage="No projects yet."
      (queryChange)="onSearch($event)"
      (sortChange)="onSort($event)"
      (pageChange)="onPage($event)"
    />
  `,
})
export class ProjectsComponent implements OnInit {
  cols: Column[] = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'status', label: 'Status', type: 'badge' },
    { key: 'priority', label: 'Priority', type: 'badge' },
    { key: 'description', label: 'Description' },
  ];
  page = signal({ items: [] as Project[], total: 0, page: 1, page_size: 20 });
  loading = signal(true);
  showCreate = signal(false);
  q = signal('');
  sortBy = signal('');
  sortOrder = signal<'asc' | 'desc'>('desc');
  form = this.fb.group({ name: ['', Validators.required], description: [''], priority: ['medium'] });
  canCreate = () => this.auth.hasRole(['org_admin', 'project_manager']);

  constructor(private fb: FormBuilder, private api: ApiService, public auth: AuthService, private toast: ToastService) {}
  ngOnInit() { this.load(); }

  load() {
    this.loading.set(true);
    const sort = this.sortBy() ? (this.sortOrder() === 'asc' ? this.sortBy() : '-' + this.sortBy()) : '';
    this.api.list<Project>('/projects', { q: this.q(), sort, page: this.page().page, page_size: this.page().page_size }).subscribe({
      next: p => { this.page.set(p); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
  onSearch(v: string) { this.q.set(v); this.page.update(p => ({ ...p, page: 1 })); this.load(); }
  onSort(e: { by: string; order: 'asc' | 'desc' }) { this.sortBy.set(e.by); this.sortOrder.set(e.order); this.load(); }
  onPage(p: number) { this.page.update(x => ({ ...x, page: p })); this.load(); }
  create() {
    this.api.post('/projects', this.form.value).subscribe({
      next: () => { this.toast.show('Project created'); this.form.reset({ priority: 'medium' }); this.showCreate.set(false); this.load(); },
    });
  }
}
