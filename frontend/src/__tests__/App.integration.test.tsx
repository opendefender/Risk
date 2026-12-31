// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

/** @vitest-environment jsdom */
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import App from '../App';
import { useAuthStore } from '../hooks/useAuthStore';

// Mock auth store (path must match the import above — was ../../ which mocked
// nothing, so vi.mocked(useAuthStore) was not a mock).
vi.mock('../hooks/useAuthStore');

// Mock Sonner toast
vi.mock('sonner', () => ({
  Toaster: () => null,
  toast: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

// Mock API
vi.mock('../lib/api', () => ({
  api: {
    // The two reads the shell cannot render without: a finished onboarding (or
    // the guard sends every signed-in test to the wizard) and a profile.
    get: vi.fn((url: string) => {
      if (url === '/onboarding/state') return Promise.resolve({ data: { completed: true } });
      if (url === '/users/me') return Promise.resolve({ data: { effective: {} } });
      return Promise.resolve({ data: {} });
    }),
    post: vi.fn().mockResolvedValue({ data: {} }),
    put: vi.fn().mockResolvedValue({ data: {} }),
    patch: vi.fn().mockResolvedValue({ data: {} }),
    delete: vi.fn().mockResolvedValue({ data: {} }),
  },
}));

// main.tsx provides the query client; without one the signed-in tree throws on
// its first query and every "is absent" assertion passes on an empty page.
// The address outlives a test: the signed-out one leaves it on /login.
const renderSignedIn = () => {
  window.history.pushState({}, '', '/');
  return render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <App />
    </QueryClientProvider>,
  );
};

describe('App Integration', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should render Login page when not authenticated', async () => {
    vi.mocked(useAuthStore).mockImplementation((selector: any) => {
      const store = {
        isAuthenticated: false,
        user: null,
      };
      return selector(store as any);
    });

    // App renders its own <BrowserRouter>; don't double-wrap.
    render(<App />);

    // AuthScreen is lazy (App.tsx:42) behind <Suspense fallback={<RouteFallback />}>,
    // so the first synchronous paint is the fallback, not the form. The previous
    // version asserted with getByTestId immediately and therefore tested the
    // fallback — it passed only while the chunk happened to resolve first, and
    // failed permanently once it did not.
    //
    // findBy* is the right tool here specifically BECAUSE the route does render:
    // probed on this branch, the form appears once the chunk resolves. If the
    // route rendered nothing, this would time out rather than paper over it —
    // which is the difference between waiting for a known-good async boundary
    // and hiding a broken one.
    expect(await screen.findByTestId('login-email')).toBeInTheDocument();
    expect(screen.getByTestId('login-password')).toBeInTheDocument();
    expect(screen.getByTestId('login-submit')).toBeInTheDocument();
  });

  it('should render Dashboard when authenticated', async () => {
    vi.mocked(useAuthStore).mockImplementation((selector: any) => {
      const store = {
        isAuthenticated: true,
        user: { id: '1', email: 'test@example.com', full_name: 'Test User', role: 'analyst' },
        token: 'fake-token',
      };
      return selector(store as any);
    });

    // App renders its own <BrowserRouter>; don't double-wrap.
    renderSignedIn();

    // Wait for the shell before asserting an absence: checked on the first
    // paint, "no sign-in form" is true of the loading fallback too.
    expect(await screen.findByTestId('nav-dashboard')).toBeInTheDocument();
    expect(screen.queryByTestId('login-submit')).not.toBeInTheDocument();
  });

  it('should handle protected routes', async () => {
    const mockUser = {
      id: '1',
      email: 'test@example.com',
      full_name: 'Test User',
      role: 'analyst',
    };

    vi.mocked(useAuthStore).mockImplementation((selector: any) => {
      const store = {
        isAuthenticated: true,
        user: mockUser,
        token: 'fake-token',
      };
      return selector(store as any);
    });

    // App renders its own <BrowserRouter>; don't double-wrap.
    renderSignedIn();

    // Wait for the shell before asserting an absence: checked on the first
    // paint, "no sign-in form" is true of the loading fallback too.
    expect(await screen.findByTestId('nav-dashboard')).toBeInTheDocument();
    expect(screen.queryByTestId('login-submit')).not.toBeInTheDocument();
  });
});
