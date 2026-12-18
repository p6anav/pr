import { TestBed } from '@angular/core/testing';
import { ReactiveFormsModule } from '@angular/forms';
import { HttpClientTestingModule } from '@angular/common/http/testing';
import { RouterTestingModule } from '@angular/router/testing';
import { LoginComponent } from './login.component';
import { AuthService } from '../../core/auth/auth.service';

describe('LoginComponent', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [LoginComponent, ReactiveFormsModule, HttpClientTestingModule, RouterTestingModule],
      providers: [AuthService],
    });
  });

  it('form is invalid when empty', () => {
    const fx = TestBed.createComponent(LoginComponent);
    const c = fx.componentInstance;
    expect(c.form.invalid).toBeTrue();
  });

  it('form is valid with valid email + password', () => {
    const fx = TestBed.createComponent(LoginComponent);
    const c = fx.componentInstance;
    c.form.setValue({ email: 'a@b.com', password: 'password1' });
    expect(c.form.valid).toBeTrue();
  });
});
