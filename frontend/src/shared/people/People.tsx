// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// People on an item (#1949). One person is a bubble and a name. Several are a
// row of bubbles that overlap, part on hover or focus, and list everybody.

import type { CSSProperties, ReactNode } from 'react';

import { useI18n } from '../../hooks/useI18n';
import { Tooltip } from '../ds';
import { cn } from '../ds/cn';
import { UserAvatar } from '../UserAvatar';
import { resolvePeople, type Person, type PersonRef } from './people';
import { useDirectory } from './useDirectory';

const Bubble = ({ person, size }: { person: Person; size: number }) => (
  <UserAvatar userId={person.id} name={person.name} hasAvatar={person.hasAvatar} size={size} />
);

export function PeopleStack({
  people,
  max,
  size,
  showEmail,
}: {
  people: Person[];
  max: number;
  size: number;
  showEmail: boolean;
}) {
  const { t } = useI18n();
  // "+1" would take the room of the person it hides.
  const shown = people.length > max ? people.slice(0, max - 1) : people;
  const hidden = people.length - shown.length;
  const label = people
    .map((p) => {
      const more = [p.role, showEmail && p.email !== p.name && p.email].filter(Boolean).join(', ');
      return more ? `${p.name} (${more})` : p.name;
    })
    .join(', ');

  return (
    <Tooltip
      content={
        <span className="grid gap-1.5 py-1">
          {people.map((p) => (
            <span key={p.id ?? p.name} className="flex items-center gap-2">
              <Bubble person={p} size={20} />
              <span className="min-w-0">
                <span className="block truncate">{p.name}</span>
                {p.email && p.email !== p.name && (
                  <span className="block truncate text-fg-muted">{p.email}</span>
                )}
                {p.role && <span className="block text-fg-muted">{p.role}</span>}
              </span>
            </span>
          ))}
        </span>
      }
    >
      <span
        role="img"
        tabIndex={0}
        aria-label={t('people.group', { count: people.length, names: label })}
        className="or-people"
        data-testid="people-stack"
        style={{ '--bubble': `${size}px` } as CSSProperties}
      >
        {shown.map((p, i) => (
          <span
            key={p.id ?? p.name}
            className="or-people-slot"
            style={{ '--i': i } as CSSProperties}
          >
            <span className="or-people-bubble">
              <Bubble person={p} size={size} />
            </span>
          </span>
        ))}
        {hidden > 0 && (
          <span className="or-people-slot" style={{ '--i': shown.length } as CSSProperties}>
            <span
              className="or-people-bubble or-people-more"
              style={{ width: size, height: size, fontSize: Math.max(10, Math.round(size * 0.4)) }}
            >
              +{hidden}
            </span>
          </span>
        )}
      </span>
    </Tooltip>
  );
}

export interface PeopleProps {
  /** Who the record names, in order of importance. Unknown parts may be empty. */
  of: readonly PersonRef[];
  size?: number;
  /** Bubbles shown before "+n". */
  max?: number;
  /** Shown when nobody is named. */
  empty?: ReactNode;
  /** Names are free and not unique: where the exact account matters, say it. */
  showEmail?: boolean;
  className?: string;
}

/** Whoever is on this item: a bubble and a name, or a row of bubbles. */
export function People({
  of,
  size = 24,
  max = 4,
  empty = '—',
  showEmail = false,
  className,
}: PeopleProps) {
  const { members } = useDirectory();
  const people = resolvePeople(members, of);

  if (people.length === 0) return <>{empty}</>;
  if (people.length > 1)
    return <PeopleStack people={people} max={max} size={size} showEmail={showEmail} />;
  const [only] = people;
  return (
    <span
      className={cn('inline-flex min-w-0 max-w-full items-center gap-2 align-middle', className)}
      title={only.email && only.email !== only.name ? only.email : undefined}
      data-testid="person"
    >
      <Bubble person={only} size={size} />
      <span className="min-w-0 truncate">
        {only.name}
        {showEmail && only.email && only.email !== only.name && (
          <span className="text-fg-muted"> ({only.email})</span>
        )}
      </span>
    </span>
  );
}
