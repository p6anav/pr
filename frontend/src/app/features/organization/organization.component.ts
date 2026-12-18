import { Component, signal, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { ApiService } from '../../core/api/api.service';
import { ToastService } from '../../core/toast.service';

@Component({
  selector: 'app-organization',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  template: `
    <div class="topbar"><h2>Organization Profile</h2></div>
    <div class="card" style="max-width:600px">
      <form [formGroup]="form" (ngSubmit)="save()">
        <label>Organization Name</label><input formControlName="name" />
        <label>Contact Email</label><input formControlName="contact_email" type="email" />
        <div class="row" style="margin-top:16px">
          <button class="btn" [disabled]="form.invalid || loading()">Save</button>
        </div>
      </form>
    </div>
  `,
})
export class OrganizationComponent implements OnInit {
  form = this.fb.group({
    name: ['', Validators.required],
    contact_email: ['', [Validators.required, Validators.email]],
  });
  loading = signal(false);
  constructor(private fb: FormBuilder, private api: ApiService, private toast: ToastService) {}
  ngOnInit() {
    this.api.get<any>('/org').subscribe(t => this.form.patchValue({ name: t.name, contact_email: t.contact_email }));
  }
  save() {
    this.loading.set(true);
    this.api.patch('/org', this.form.value).subscribe({
      next: () => { this.loading.set(false); this.toast.show('Organization updated'); },
      error: () => this.loading.set(false),
    });
  }
}
