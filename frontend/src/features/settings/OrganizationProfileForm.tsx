// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Settings › General — the editable organization profile (#299).
//
// Rendered only when the server says the caller may edit (`can_edit`); the
// read-only view stays the answer for everyone else. The rules below mirror
// domain.OrganizationProfilePatch.Normalize so a value the form accepts is a
// value the API accepts — the server stays the authority and its named 400 is
// shown when the two ever disagree.

import { useEffect, useMemo } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { useFormDraft } from '../../shared/drafts/useFormDraft';
import { DraftOffer } from '../../shared/drafts/DraftOffer';
import { editedValues, putBack } from '../../shared/drafts/editedValues';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';

import {
  Button,
  Field,
  Input,
  Select,
  Switch,
  Textarea,
  useSuccessFeedback,
} from '../../shared/ds';
import { apiErrorMessage } from '../../lib/apiError';
import { ENABLED_LOCALES, LOCALES } from '../../i18n/locales';
import { useI18n } from '../../hooks/useI18n';
import { ACCENT_PRESETS } from '../../shared/accentPresets';
import {
  DATE_FORMATS,
  ORG_SIZES,
  type OrganizationProfilePatch,
  type OrganizationView,
} from '../organization/organizationService';
import { useUpdateOrganization } from '../organization/useOrganization';
import {
  organizationProfileSchema,
  type OrganizationProfileValues,
} from './organizationProfileSchema';

type Tr = (fr: string, en: string) => string;

/** Every IANA zone the browser knows, or a short list where it cannot say. */
function timeZones(): string[] {
  try {
    return Intl.supportedValuesOf('timeZone');
  } catch {
    return [
      'UTC',
      'Africa/Douala',
      'Africa/Abidjan',
      'Africa/Casablanca',
      'Europe/Paris',
      'America/Montreal',
    ];
  }
}

function valuesOf(org: OrganizationView): OrganizationProfileValues {
  return {
    name: org.name ?? '',
    industry: org.industry ?? '',
    size: org.size ?? '',
    website: org.website ?? '',
    description: org.description ?? '',
    timezone: org.timezone ?? '',
    default_locale: org.default_locale ?? '',
    date_format: org.date_format ?? '',
    accent: org.accent ?? '',
    // Absent from an older server means the default: on (#910).
    online_vuln_lookup: org.online_vuln_lookup ?? true,
  };
}

/** What is kept of a profile that was not saved: the edited fields only (#2036). */
const organizationDraftSchema = z.object({
  values: z
    .object({
      name: z.string(),
      industry: z.string(),
      size: z.string(),
      website: z.string(),
      description: z.string(),
      timezone: z.string(),
      default_locale: z.string(),
      date_format: z.string(),
      accent: z.union([z.enum(ACCENT_PRESETS), z.literal('')]),
      online_vuln_lookup: z.boolean(),
    })
    .partial(),
});

/** One card per subject. The legend floats so that it sits inside the card, and
 *  controls line up on their bottom edge whether or not a field has a hint. */
const SECTION = 'or-card m-0 border-0 px-[22px] py-5 grid gap-4 items-end min-w-0';

export function OrganizationProfileForm({ org, tr }: { org: OrganizationView; tr: Tr }) {
  const { t } = useI18n();
  const update = useUpdateOrganization();
  const { feedback, flashSuccess } = useSuccessFeedback();
  const schema = useMemo(() => organizationProfileSchema(tr), [tr]);
  const zones = useMemo(() => timeZones(), []);
  const {
    register,
    handleSubmit,
    reset,
    watch,
    setValue,
    formState: { errors, dirtyFields },
  } = useForm<OrganizationProfileValues>({
    resolver: zodResolver(schema),
    defaultValues: valuesOf(org),
  });

  // Re-sync when the saved profile changes underneath the form (another tab, a
  // rollback). The fields being edited keep what was typed, a refused save
  // included (#2036).
  useEffect(() => {
    reset(valuesOf(org), { keepDirtyValues: true });
  }, [org, reset]);

  // Not `isDirty`: a reset that keeps the typed fields turns it off.
  const edited = Object.keys(dirtyFields).length > 0;
  const draft = useFormDraft({
    form: 'organization-profile',
    schema: organizationDraftSchema,
    content: { values: editedValues(watch(), dirtyFields) },
    dirty: edited,
    saving: update.isPending,
    keptMessage: t('drafts.kept.organization'),
    restore: (kept) => {
      reset(valuesOf(org));
      putBack(kept.values, setValue);
    },
  });

  const onSubmit = (values: OrganizationProfileValues) => {
    const { online_vuln_lookup, ...rest } = values;
    const patch: OrganizationProfilePatch = {
      ...(rest as OrganizationProfilePatch),
      online_vuln_lookup: online_vuln_lookup ? 'on' : 'off',
    };
    // A promise, not `mutate` callbacks: those are dropped when the person has
    // left the page before the answer.
    update.mutateAsync(patch).then(
      (saved) => {
        draft.clear();
        reset(valuesOf(saved));
        // The check is a claim the SERVER accepted the write, so it fires
        // only from this callback, never optimistically.
        flashSuccess();
        toast.success(tr('Profil de l’organisation enregistré', 'Organization profile saved'));
      },
      (err: unknown) => {
        if (draft.failedAfterLeaving(apiErrorMessage(err))) return;
        toast.error(
          apiErrorMessage(err) ||
            tr(
              'Le profil de l’organisation n’a pas pu être enregistré. Vos modifications restent dans le formulaire.',
              'The organization profile could not be saved. Your changes are still in the form.',
            ),
        );
      },
    );
  };

  const status = (k: keyof OrganizationProfileValues) => (errors[k] ? 'invalid' : 'default');
  // Kept between renders: the form renders at every key, and there are 400 zones.
  const zoneOptions = useMemo(() => {
    const all = org.timezone && !zones.includes(org.timezone) ? [org.timezone, ...zones] : zones;
    return all.map((z) => (
      <option key={z} value={z}>
        {z}
      </option>
    ));
  }, [org.timezone, zones]);

  return (
    <form
      onSubmit={handleSubmit(onSubmit)}
      noValidate
      data-testid="org-profile-form"
      className="flex flex-col gap-4"
    >
      {/* Nothing typed during a save could be part of it. */}
      <fieldset disabled={update.isPending} className="contents">
        <DraftOffer
          draft={draft}
          name={t('drafts.unsaved')}
          hint={t('drafts.unsavedHint')}
          disabled={update.isPending}
          testId="organization-draft"
        />
        <div className="grid gap-4 items-start xl:grid-cols-2">
          <fieldset
            className={SECTION}
            style={{ gridTemplateColumns: 'repeat(auto-fit,minmax(min(100%,180px),1fr))' }}
          >
            <legend className="float-left w-full col-span-full text-[14px] font-medium text-ink">
              {tr('Identité', 'Identity')}
            </legend>
            <Field
              label={tr('Nom', 'Name')}
              required
              message={errors.name?.message}
              status={status('name')}
            >
              <Input {...register('name')} autoComplete="organization" />
            </Field>
            <Field
              label={tr('Secteur', 'Industry')}
              message={errors.industry?.message}
              status={status('industry')}
            >
              <Input {...register('industry')} placeholder={tr('ex. Banque', 'e.g. Banking')} />
            </Field>
            <Field label={tr('Taille', 'Size')}>
              <Select {...register('size')}>
                <option value="">{tr('Non précisée', 'Not specified')}</option>
                {ORG_SIZES.map((s) => (
                  <option key={s} value={s}>
                    {tr(`${s} personnes`, `${s} people`)}
                  </option>
                ))}
              </Select>
            </Field>
            <Field
              label={tr('Site web', 'Website')}
              message={errors.website?.message}
              status={status('website')}
            >
              <Input {...register('website')} type="url" inputMode="url" placeholder="https://" />
            </Field>
            <Field
              label={tr('Description', 'Description')}
              message={errors.description?.message}
              status={status('description')}
              className="col-span-full"
            >
              <Textarea {...register('description')} rows={3} />
            </Field>
          </fieldset>
          <div className="grid gap-4">
            <fieldset
              className={SECTION}
              style={{ gridTemplateColumns: 'repeat(auto-fit,minmax(min(100%,180px),1fr))' }}
            >
              <legend className="float-left w-full col-span-full text-[14px] font-medium text-ink">
                {tr('Régionalisation', 'Regional settings')}
              </legend>
              <Field
                label={tr('Fuseau horaire', 'Time zone')}
                description={tr(
                  'Utilisé pour les échéances et les rapports.',
                  'Used for due dates and reports.',
                )}
              >
                <Select {...register('timezone')}>
                  <option value="">{tr('Non défini', 'Not set')}</option>
                  {zoneOptions}
                </Select>
              </Field>
              <Field
                label={tr('Langue par défaut', 'Default language')}
                description={tr(
                  'Pour les membres qui n’en ont pas choisi.',
                  'For members who have not chosen one.',
                )}
              >
                <Select {...register('default_locale')}>
                  <option value="">{tr('Non définie', 'Not set')}</option>
                  {ENABLED_LOCALES.map((c) => (
                    <option key={c} value={c}>
                      {LOCALES[c].nativeName}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label={tr('Format de date', 'Date format')}>
                <Select {...register('date_format')}>
                  <option value="">{tr('Selon la langue', 'Follow the language')}</option>
                  {DATE_FORMATS.map((f) => (
                    <option key={f} value={f}>
                      {f}
                    </option>
                  ))}
                </Select>
              </Field>
            </fieldset>

            <fieldset
              className={SECTION}
              style={{ gridTemplateColumns: 'repeat(auto-fit,minmax(min(100%,180px),1fr))' }}
            >
              <legend className="float-left w-full col-span-full text-[14px] font-medium text-ink">
                {tr('Identité visuelle', 'Branding')}
              </legend>
              <Field
                label={tr('Couleur d’accent', 'Accent color')}
                description={tr(
                  'Appliquée à l’interface de tous les membres. Chacun peut la changer sur son appareil.',
                  'Applied to every member’s interface. Anyone can change it on their own device.',
                )}
              >
                <Select {...register('accent')} data-testid="org-accent">
                  <option value="">{tr('Par défaut', 'Default')}</option>
                  {ACCENT_PRESETS.map((a) => (
                    <option key={a} value={a}>
                      {t(`accent.${a}`)}
                    </option>
                  ))}
                </Select>
              </Field>
            </fieldset>
          </div>
        </div>

        <fieldset className={SECTION}>
          <legend className="float-left w-full col-span-full text-[14px] font-medium text-ink">
            {tr('Données envoyées', 'Data sent out')}
          </legend>
          <Switch
            {...register('online_vuln_lookup')}
            data-testid="org-online-vuln-lookup"
            label={tr('Recherche de vulnérabilités en ligne', 'Online vulnerability lookup')}
            description={tr(
              'Pour trouver les vulnérabilités des hôtes où l’agent OpenDefender Risk est installé, OpenDefender Risk envoie le nom, la version et l’écosystème de leurs paquets à OSV (Linux) et NVD (Windows). Jamais de nom d’hôte, d’adresse IP ni d’identifiant de votre organisation. Désactivée, les paquets restent listés mais ne sont pas vérifiés.',
              'To find vulnerabilities on hosts running the OpenDefender Risk agent, OpenDefender Risk sends the name, version and ecosystem of their packages to OSV (Linux) and NVD (Windows). Never a hostname, an IP address or your organization’s identity. Turned off, packages stay listed but are not checked.',
            )}
          />
        </fieldset>
      </fieldset>

      <div className="flex justify-end gap-2">
        <Button
          type="button"
          variant="ghost"
          disabled={!edited || update.isPending}
          onClick={() => reset(valuesOf(org))}
        >
          {tr('Annuler', 'Cancel')}
        </Button>
        <Button
          type="submit"
          variant="primary"
          feedback={feedback}
          disabled={!edited || update.isPending}
          data-testid="org-profile-save"
        >
          {update.isPending ? tr('Enregistrement…', 'Saving…') : tr('Enregistrer', 'Save')}
        </Button>
      </div>
    </form>
  );
}
