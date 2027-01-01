// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Settings › My profile (#719): the signed-in person's identity, avatar and
// preferences. Everything here acts on the session's own account.

import { useEffect, useMemo, useRef } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';

import { Button, Field, Input, Select, Textarea } from '../../shared/ds';
import { Card, ErrorState, SkeletonRows } from '../../shared/ui';
import { UserAvatar } from '../../shared/UserAvatar';
import { apiErrorMessage } from '../../lib/apiError';
import { useI18n } from '../../hooks/useI18n';
import { useFormDraft } from '../../shared/drafts/useFormDraft';
import { DraftOffer } from '../../shared/drafts/DraftOffer';
import { editedValues, putBack } from '../../shared/drafts/editedValues';
import { ENABLED_LOCALES, LOCALES } from '../../i18n/locales';
import type { MyProfile, UserProfilePatch } from './profileService';
import { DATE_PATTERNS, profileSchema, THEME_MODES, type ProfileValues } from './profileSchema';
import { useDeleteAvatar, useMyProfile, useUpdateMyProfile, useUploadAvatar } from './useProfile';

type Tr = (fr: string, en: string) => string;

const MAX_AVATAR_BYTES = 1024 * 1024;
const AVATAR_TYPES = ['image/png', 'image/jpeg', 'image/webp'];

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

function valuesOf(p: MyProfile): ProfileValues {
  return {
    full_name: p.full_name ?? '',
    job_title: p.job_title ?? '',
    phone: p.phone ?? '',
    bio: p.bio ?? '',
    timezone: p.timezone ?? '',
    locale: p.locale ?? '',
    date_format: (DATE_PATTERNS as readonly string[]).includes(p.date_format)
      ? (p.date_format as ProfileValues['date_format'])
      : '',
    theme_mode: p.theme_mode ?? '',
  };
}

const Title = ({ children }: { children: React.ReactNode }) => (
  <div className="text-[14px] font-medium text-ink mb-3.5">{children}</div>
);

export function ProfileTab({ tr, beside }: { tr: Tr; beside?: React.ReactNode }) {
  const { data: profile, isLoading, isError, refetch } = useMyProfile();

  if (isLoading) {
    return (
      <Card style={{ padding: '20px 22px' }}>
        <SkeletonRows rows={5} />
      </Card>
    );
  }
  if (isError || !profile) {
    return (
      <Card style={{ padding: '20px 22px' }}>
        <ErrorState
          title={tr('Impossible de charger votre profil', 'Could not load your profile')}
          description={tr(
            'Si le problème persiste, contactez un administrateur.',
            'If it keeps happening, contact an administrator.',
          )}
          retryLabel={tr('Réessayer', 'Retry')}
          onRetry={() => void refetch()}
        />
      </Card>
    );
  }
  return (
    <>
      <div className="grid gap-4 items-start xl:grid-cols-2 mb-4 [&>*]:!mb-0">
        <AvatarCard profile={profile} tr={tr} />
        {beside}
      </div>
      <ProfileForm profile={profile} tr={tr} />
    </>
  );
}

function AvatarCard({ profile, tr }: { profile: MyProfile; tr: Tr }) {
  const input = useRef<HTMLInputElement>(null);
  const upload = useUploadAvatar();
  const remove = useDeleteAvatar();
  const busy = upload.isPending || remove.isPending;

  const onFile = (file: File | undefined) => {
    if (input.current) input.current.value = '';
    if (!file) return;
    if (!AVATAR_TYPES.includes(file.type)) {
      toast.error(
        tr('Choisissez une image PNG, JPEG ou WebP.', 'Choose a PNG, JPEG or WebP image.'),
      );
      return;
    }
    if (file.size > MAX_AVATAR_BYTES) {
      toast.error(tr('L’image doit faire 1 Mo au plus.', 'The image must be 1 MB or smaller.'));
      return;
    }
    upload.mutate(file, {
      onSuccess: () => toast.success(tr('Photo de profil mise à jour', 'Profile picture updated')),
      onError: (err) =>
        toast.error(
          apiErrorMessage(err) ||
            tr(
              'La photo n’a pas pu être envoyée. Réessayez.',
              'The picture could not be uploaded. Try again.',
            ),
        ),
    });
  };

  return (
    <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
      <Title>{tr('Photo de profil', 'Profile picture')}</Title>
      <div className="flex items-center gap-4 flex-wrap">
        <UserAvatar
          userId={profile.id}
          name={profile.full_name || profile.email}
          hasAvatar={profile.has_avatar}
          size={64}
        />
        <div className="flex flex-col gap-2">
          <div className="flex gap-2 flex-wrap">
            <input
              ref={input}
              type="file"
              accept={AVATAR_TYPES.join(',')}
              className="sr-only"
              id="avatar-file"
              data-testid="avatar-input"
              aria-label={tr('Fichier de la photo de profil', 'Profile picture file')}
              onChange={(e) => onFile(e.target.files?.[0])}
            />
            <Button
              type="button"
              variant="secondary"
              disabled={busy}
              onClick={() => input.current?.click()}
            >
              {profile.has_avatar ? tr('Remplacer', 'Replace') : tr('Téléverser', 'Upload')}
            </Button>
            {profile.has_avatar && (
              <Button
                type="button"
                variant="ghost"
                disabled={busy}
                onClick={() =>
                  remove.mutate(undefined, {
                    onSuccess: () => toast.success(tr('Photo retirée', 'Picture removed')),
                    onError: (err) =>
                      toast.error(
                        apiErrorMessage(err) ||
                          tr(
                            'La photo n’a pas pu être retirée. Réessayez.',
                            'The picture could not be removed. Try again.',
                          ),
                      ),
                  })
                }
              >
                {tr('Retirer', 'Remove')}
              </Button>
            )}
          </div>
          <p className="text-[11.5px] text-ink-muted">
            {tr('PNG, JPEG ou WebP, 1 Mo maximum.', 'PNG, JPEG or WebP, 1 MB maximum.')}
          </p>
        </div>
      </div>
    </Card>
  );
}

/** What is kept of a profile that was not saved: the edited fields only (#2036). */
const profileDraftSchema = z.object({
  values: z
    .object({
      full_name: z.string(),
      job_title: z.string(),
      phone: z.string(),
      bio: z.string(),
      timezone: z.string(),
      locale: z.string(),
      date_format: z.union([z.enum(DATE_PATTERNS), z.literal('')]),
      theme_mode: z.union([z.enum(THEME_MODES), z.literal('')]),
    })
    .partial(),
});

function ProfileForm({ profile, tr }: { profile: MyProfile; tr: Tr }) {
  const { t } = useI18n();
  const update = useUpdateMyProfile();
  const schema = useMemo(() => profileSchema(tr), [tr]);
  const zones = useMemo(() => timeZones(), []);
  const {
    register,
    handleSubmit,
    reset,
    watch,
    setValue,
    formState: { errors, dirtyFields },
  } = useForm<ProfileValues>({ resolver: zodResolver(schema), defaultValues: valuesOf(profile) });

  useEffect(() => {
    // Only the fields being edited keep what was typed: a language or a theme
    // switched in the header meanwhile must not be undone by this form (#1923).
    reset(valuesOf(profile), { keepDirtyValues: true });
  }, [profile, reset]);

  const onSubmit = (values: ProfileValues) => {
    const patch: UserProfilePatch = Object.fromEntries(
      Object.entries(values).filter(([field]) => dirtyFields[field as keyof ProfileValues]),
    );
    // A promise, not `mutate` callbacks: those are dropped when the person has
    // left the page before the answer.
    update.mutateAsync(patch).then(
      (saved) => {
        draft.clear();
        reset(valuesOf(saved));
        toast.success(tr('Profil enregistré', 'Profile saved'));
      },
      // The effect above puts the saved values back around what was typed.
      (err: unknown) => {
        if (draft.failedAfterLeaving(apiErrorMessage(err))) return;
        toast.error(
          apiErrorMessage(err) ||
            tr(
              'Votre profil n’a pas pu être enregistré. Vos modifications restent dans le formulaire.',
              'Your profile could not be saved. Your changes are still in the form.',
            ),
        );
      },
    );
  };

  // Not `isDirty`: a reset that keeps the typed fields turns it off.
  const edited = Object.keys(dirtyFields).length > 0;
  const draft = useFormDraft({
    form: 'my-profile',
    schema: profileDraftSchema,
    content: { values: editedValues(watch(), dirtyFields) },
    dirty: edited,
    saving: update.isPending,
    keptMessage: t('drafts.kept.profile'),
    restore: (kept) => {
      reset(valuesOf(profile));
      putBack(kept.values, setValue);
    },
  });
  const status = (k: keyof ProfileValues) => (errors[k] ? 'invalid' : 'default');
  // Kept between renders: the form renders at every key, and there are 400 zones.
  const zoneOptions = useMemo(() => {
    const all =
      profile.timezone && !zones.includes(profile.timezone) ? [profile.timezone, ...zones] : zones;
    return all.map((z) => (
      <option key={z} value={z}>
        {z}
      </option>
    ));
  }, [profile.timezone, zones]);
  const orgDefault = (value: string | undefined) =>
    value
      ? tr(`Selon l’organisation (${value})`, `Follow the organization (${value})`)
      : tr('Selon l’organisation', 'Follow the organization');
  const grid = { gridTemplateColumns: 'repeat(auto-fit,minmax(min(100%,180px),1fr))' };

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate data-testid="profile-form">
      {/* Nothing typed during a save could be part of it. */}
      <fieldset disabled={update.isPending} className="contents">
        {draft.offered && (
          <div className="mb-4">
            <DraftOffer
              draft={draft}
              name={t('drafts.unsaved')}
              hint={t('drafts.unsavedHint')}
              disabled={update.isPending}
              testId="profile-draft"
            />
          </div>
        )}
        <div className="grid gap-4 items-start xl:grid-cols-2 [&>*]:!mb-0 mb-4">
          <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
            <Title>{tr('Identité', 'Identity')}</Title>
            <div className="grid gap-4 items-end" style={grid}>
              <Field
                label={tr('Nom complet', 'Full name')}
                required
                message={errors.full_name?.message}
                status={status('full_name')}
              >
                <Input {...register('full_name')} autoComplete="name" />
              </Field>
              <Field
                label={tr('Fonction', 'Job title')}
                message={errors.job_title?.message}
                status={status('job_title')}
              >
                <Input
                  {...register('job_title')}
                  autoComplete="organization-title"
                  placeholder={tr('ex. RSSI', 'e.g. CISO')}
                />
              </Field>
              <Field
                label={tr('Téléphone', 'Phone')}
                message={errors.phone?.message}
                status={status('phone')}
              >
                <Input {...register('phone')} type="tel" autoComplete="tel" />
              </Field>
              <Field
                label={tr('E-mail', 'Email')}
                description={tr('Géré par votre administrateur.', 'Managed by your administrator.')}
              >
                <Input value={profile.email} readOnly disabled />
              </Field>
              <Field
                label={tr('Bio', 'Bio')}
                message={errors.bio?.message}
                status={status('bio')}
                className="col-span-full"
              >
                <Textarea {...register('bio')} rows={3} />
              </Field>
            </div>
          </Card>

          <Card style={{ padding: '20px 22px', marginBottom: 16 }}>
            <Title>{tr('Préférences', 'Preferences')}</Title>
            <div className="grid gap-4" style={grid}>
              <Field label={tr('Langue', 'Language')}>
                <Select {...register('locale')}>
                  <option value="">{tr('Selon ce navigateur', 'Follow this browser')}</option>
                  {ENABLED_LOCALES.map((c) => (
                    <option key={c} value={c}>
                      {LOCALES[c].nativeName}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label={tr('Thème', 'Theme')}>
                <Select {...register('theme_mode')}>
                  <option value="">{tr('Selon cet appareil', 'Follow this device')}</option>
                  {THEME_MODES.map((m) => (
                    <option key={m} value={m}>
                      {m === 'light'
                        ? tr('Clair', 'Light')
                        : m === 'dark'
                          ? tr('Sombre', 'Dark')
                          : tr('Système', 'System')}
                    </option>
                  ))}
                </Select>
              </Field>
              <Field label={tr('Fuseau horaire', 'Time zone')}>
                <Select {...register('timezone')}>
                  <option value="">
                    {orgDefault(profile.timezone ? undefined : profile.effective.timezone)}
                  </option>
                  {zoneOptions}
                </Select>
              </Field>
              <Field label={tr('Format de date', 'Date format')}>
                <Select {...register('date_format')}>
                  <option value="">
                    {orgDefault(profile.date_format ? undefined : profile.effective.date_format)}
                  </option>
                  {DATE_PATTERNS.map((f) => (
                    <option key={f} value={f}>
                      {f}
                    </option>
                  ))}
                </Select>
              </Field>
            </div>
          </Card>
        </div>
      </fieldset>

      <div className="flex justify-end gap-2">
        <Button
          type="button"
          variant="ghost"
          disabled={!edited || update.isPending}
          onClick={() => reset(valuesOf(profile))}
        >
          {tr('Annuler', 'Cancel')}
        </Button>
        <Button
          type="submit"
          variant="primary"
          disabled={!edited || update.isPending}
          data-testid="profile-save"
        >
          {update.isPending ? tr('Enregistrement…', 'Saving…') : tr('Enregistrer', 'Save')}
        </Button>
      </div>
    </form>
  );
}
