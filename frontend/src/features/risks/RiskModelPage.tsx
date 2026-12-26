// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// /risks/model: start the risk map from the model for a sector and a country
// (#1781). Open at any time: what the register already has is shown and locked,
// so coming back only adds what is missing.

import { useState } from 'react';
import { useNavigate } from 'react-router';
import { toast } from 'sonner';

import { useAuthStore } from '../../hooks/useAuthStore';
import { useI18n } from '../../hooks/useI18n';
import { i18n } from '../../services/activationService';
import { Button, Field, Listbox } from '../../shared/ds';
import { EmptyState, PageFrame, PageHeader } from '../../shared/ui';
import { COUNTRIES } from '../onboarding/countries';
import { StarterAddError } from '../onboarding/StarterAddError';
import { StarterRiskList } from '../onboarding/StarterRiskList';
import { openStarterKeys } from '../onboarding/starterSelection';
import {
  useAdoptStarterRisks,
  useOnboardingSuggestions,
  useStarterRisks,
} from '../onboarding/useActivation';

const NO_COUNTRY = 'none';

export function RiskModelPage() {
  const { t, locale } = useI18n();
  const navigate = useNavigate();
  const canCreate = useAuthStore((s) => s.hasPermission('risks:create'));

  // Undefined until the user changes it: the server then uses their onboarding
  // answers, and says which ones it used.
  const [industry, setIndustry] = useState<string>();
  const [country, setCountry] = useState<string>();
  const [excluded, setExcluded] = useState<string[]>([]);

  const { data: suggestions, isLoading: sectorsLoading } = useOnboardingSuggestions();
  const {
    data: offer,
    isLoading,
    isPlaceholderData: changing,
    refetch,
  } = useStarterRisks({ industry, country }, canCreate);
  const adopt = useAdoptStarterRisks();

  if (!canCreate) {
    return (
      <PageFrame>
        <PageHeader title={t('riskModel.title')} />
        <EmptyState variant="no-permission" title={t('riskModel.forbidden')} />
      </PageFrame>
    );
  }

  const open = openStarterKeys(offer);
  const selected = open.filter((k) => !excluded.includes(k));

  const add = () =>
    adopt.mutate(selected, {
      onSuccess: (result) => {
        toast.success(t('riskModel.added', { count: result.created.length }));
        navigate('/risks');
      },
    });

  return (
    <PageFrame>
      <PageHeader title={t('riskModel.title')} subtitle={t('riskModel.intro')} />

      <div className="mb-6 grid max-w-2xl grid-cols-1 gap-4 sm:grid-cols-2">
        <Field label={t('riskModel.sector')}>
          <Listbox
            value={industry ?? offer?.industry}
            onChange={(v) => {
              adopt.reset();
              setIndustry(v);
            }}
            loading={sectorsLoading}
            placeholder={t('riskModel.sectorPlaceholder')}
            options={(suggestions?.sectors ?? []).map((s) => ({
              value: s.key,
              label: i18n(s.label_i18n, locale),
            }))}
          />
        </Field>
        <Field label={t('riskModel.country')}>
          <Listbox
            value={(country ?? offer?.country) || NO_COUNTRY}
            onChange={(v) => {
              adopt.reset();
              setCountry(v === NO_COUNTRY ? '' : v);
            }}
            options={[
              { value: NO_COUNTRY, label: t('riskModel.noCountry') },
              ...COUNTRIES.map((c) => ({ value: c.code, label: locale === 'fr' ? c.fr : c.en })),
            ]}
          />
        </Field>
      </div>

      <StarterRiskList
        offer={offer}
        loading={isLoading || changing}
        selected={selected}
        // Kept across sectors: a statement unticked once stays unticked.
        onChange={(keys) =>
          setExcluded([
            ...excluded.filter((k) => !open.includes(k)),
            ...open.filter((k) => !keys.includes(k)),
          ])
        }
        onRetry={() => void refetch()}
      />

      {adopt.isError && <StarterAddError error={adopt.error} />}

      {offer && (
        <div className="mt-6 flex flex-wrap items-center gap-3">
          {open.length > 0 ? (
            <Button
              variant="primary"
              onClick={add}
              loading={adopt.isPending}
              disabled={selected.length === 0 || changing || adopt.isPending}
              data-testid="risk-model-add"
            >
              {t('riskModel.add', { count: selected.length })}
            </Button>
          ) : (
            <p className="m-0 text-[13px] text-ink-soft">{t('riskModel.allAdded')}</p>
          )}
          <Button variant="secondary" onClick={() => navigate('/risks')}>
            {t('riskModel.back')}
          </Button>
        </div>
      )}
    </PageFrame>
  );
}
