// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** @vitest-environment jsdom */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router';
import { useUIStore } from '../../../store/uiStore';
import { CreateAuditDialog, CreateRemediationDialog } from '../AuditRemediationModals';
import { CreateControlDialog, CreateFrameworkDialog } from '../ComplianceModals';

vi.mock('../../../lib/api', () => ({
  api: {
    get: () => new Promise(() => {}),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

const onClose = vi.fn();
const DIALOGS = [
  ['framework', () => <CreateFrameworkDialog onClose={onClose} />],
  ['control', () => <CreateControlDialog frameworkId="f1" onClose={onClose} />],
  ['audit', () => <CreateAuditDialog onClose={onClose} />],
  ['remediation', () => <CreateRemediationDialog onClose={onClose} controlLabel="A.5.1" />],
] as const;

describe('compliance dialogs ask before typed work is lost (#833)', () => {
  beforeEach(() => {
    onClose.mockClear();
    useUIStore.setState({ lang: 'fr' });
  });

  it.each(DIALOGS)('%s', async (_name, dialog) => {
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>{dialog()}</QueryClientProvider>
      </MemoryRouter>,
    );
    const cancel = () => fireEvent.click(screen.getByRole('button', { name: 'Annuler' }));
    cancel();
    expect(onClose).toHaveBeenCalledTimes(1);
    const field = screen.getAllByRole('textbox')[0];
    fireEvent.change(field, { target: { value: 'Autre chose' } });
    cancel();
    expect(onClose).toHaveBeenCalledTimes(1);
    fireEvent.click(await screen.findByRole('button', { name: 'Abandonner la saisie' }));
    expect(onClose).toHaveBeenCalledTimes(2);
  });
});
