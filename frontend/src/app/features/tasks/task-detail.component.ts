import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { ApiService } from '../../core/api/api.service';
import { ToastService } from '../../core/toast.service';

@Component({
  selector: 'app-task-detail',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterLink],
  template: `
    <div class="topbar">
      <h2>Task</h2>
      <a routerLink="/app/tasks" class="btn secondary">Back to tasks</a>
    </div>
    @if (task()) {
      <div class="card" style="margin-bottom:16px">
        <h3 style="margin:0 0 8px">{{ task().title }}</h3>
        <p style="color:#475569">{{ task().description }}</p>
        <div class="row">
          <span class="badge" [ngClass]="task().status">{{ task().status }}</span>
          <span class="badge" [ngClass]="task().priority">{{ task().priority }}</span>
        </div>
      </div>
      <div class="card" style="margin-bottom:16px">
        <h3 style="margin-top:0">Comments</h3>
        @if (comments().length === 0) { <div class="empty" style="padding:16px">No comments yet.</div> }
        @else {
          @for (c of comments(); track c.id) {
            <div style="padding:8px 0;border-bottom:1px solid #E2E8F0;font-size:14px">{{ c.body }}</div>
          }
        }
        <div class="row" style="margin-top:12px">
          <input [(ngModel)]="newComment" placeholder="Add a comment…" />
          <button class="btn" (click)="addComment()" [disabled]="!newComment.trim()">Post</button>
        </div>
      </div>
      <div class="card">
        <h3 style="margin-top:0">Attachments</h3>
        @if (attachments().length === 0) { <div class="empty" style="padding:16px">No attachments yet.</div> }
        @else {
          @for (a of attachments(); track a.id) {
            <div style="padding:6px 0"><button type="button" class="btn secondary" (click)="download(a.id, a.filename)">{{ a.filename }} ({{ a.size }} bytes)</button></div>
          }
        }
        <input type="file" (change)="onFile($event)" style="margin-top:12px" />
      </div>
    } @else {
      <div class="empty">Loading…</div>
    }
  `,
})
export class TaskDetailComponent implements OnInit {
  task = signal<any>(null);
  comments = signal<any[]>([]);
  attachments = signal<any[]>([]);
  newComment = '';
  id = 0;

  constructor(private route: ActivatedRoute, private api: ApiService, private toast: ToastService) {}
  ngOnInit() {
    this.id = Number(this.route.snapshot.paramMap.get('id'));
    this.api.get<any>(`/tasks/${this.id}`).subscribe(t => this.task.set(t));
    this.loadComments();
    this.loadAttachments();
  }
  loadComments() { this.api.get<{ items: any[] }>(`/tasks/${this.id}/comments`).subscribe(r => this.comments.set(r.items)); }
  loadAttachments() { this.api.get<{ items: any[] }>(`/tasks/${this.id}/attachments`).subscribe(r => this.attachments.set(r.items)); }
  download(id: number, filename: string) {
    this.api.download(`/attachments/${id}/download`).subscribe(file => {
      const url = URL.createObjectURL(file);
      const link = document.createElement('a');
      link.href = url;
      link.download = filename;
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    });
  }
  addComment() {
    if (!this.newComment.trim()) return;
    this.api.post(`/tasks/${this.id}/comments`, { body: this.newComment }).subscribe(() => {
      this.newComment = '';
      this.toast.show('Comment added');
      this.loadComments();
    });
  }
  onFile(e: Event) {
    const f = (e.target as HTMLInputElement).files?.[0];
    if (!f) return;
    this.api.upload(`/tasks/${this.id}/attachments`, f).subscribe(() => {
      this.toast.show('File uploaded');
      this.loadAttachments();
      (e.target as HTMLInputElement).value = '';
    });
  }
}
