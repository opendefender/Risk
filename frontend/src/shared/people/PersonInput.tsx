// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// A text field that names a person (#1949), for the records that keep an owner
// as text. Members are suggested with their bubble, and picking one writes their
// email. Any other text is accepted: an owner may be a team or a supplier.

import { useId, useState, type KeyboardEvent } from 'react';

import { useI18n } from '../../hooks/useI18n';
import { Input } from '../ds';
import { cn } from '../ds/cn';
import { useEscapeLayer } from '../ds/useDismissableLayer';
import { UserAvatar } from '../UserAvatar';
import { resolvePerson } from './people';
import { useDirectory } from './useDirectory';

const MAX_SUGGESTIONS = 6;

export interface PersonInputProps {
  value: string;
  onChange: (value: string) => void;
  /** Enter with no suggestion highlighted. */
  onSubmit?: () => void;
  disabled?: boolean;
  placeholder?: string;
  id?: string;
  'aria-label'?: string;
}

export function PersonInput({
  value,
  onChange,
  onSubmit,
  disabled,
  placeholder,
  id,
  'aria-label': ariaLabel,
}: PersonInputProps) {
  const { t } = useI18n();
  const { members } = useDirectory();
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const [focused, setFocused] = useState(false);

  // Only a member gets a bubble: half a word is not somebody.
  const match = resolvePerson(members, { email: value });
  const person = match?.id ? match : null;
  const needle = value.trim().toLowerCase();
  // A field that already names a member offers everybody, to change person.
  const found = (
    person
      ? members
      : members.filter((m) => `${m.full_name} ${m.email}`.toLowerCase().includes(needle))
  ).slice(0, MAX_SUGGESTIONS);
  const shown = open && !disabled && found.length > 0;

  const close = () => {
    setOpen(false);
    setActive(-1);
  };
  useEscapeLayer(shown, close);

  const pick = (email: string) => {
    onChange(email);
    close();
  };

  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (!shown) {
        setOpen(true);
        return;
      }
      const last = found.length - 1;
      if (e.key === 'ArrowDown') setActive((i) => (i >= last ? 0 : i + 1));
      else setActive((i) => (i <= 0 ? last : i - 1));
    } else if (e.key === 'Enter') {
      if (shown && active >= 0) {
        e.preventDefault();
        pick(found[active].email);
      } else if (onSubmit) {
        e.preventDefault();
        close();
        onSubmit();
      }
    }
  };

  return (
    <div
      className="relative"
      onBlur={(e) => {
        if (e.currentTarget.contains(e.relatedTarget as Node | null)) return;
        setFocused(false);
        close();
      }}
    >
      {person && (
        <span
          // A new person is a new bubble, so choosing somebody shows.
          key={person.id}
          className="or-people-pop pointer-events-none absolute left-2.5 top-1/2 z-1 -mt-2.5"
        >
          <UserAvatar
            userId={person.id}
            name={person.name}
            hasAvatar={person.hasAvatar}
            size={20}
          />
        </span>
      )}
      <Input
        id={id}
        // Read, it is a person; edited, it is the email the record keeps.
        value={person && !focused ? person.name : value}
        title={person ? value : undefined}
        onFocus={() => setFocused(true)}
        disabled={disabled}
        placeholder={placeholder}
        autoComplete="off"
        role="combobox"
        aria-label={ariaLabel}
        aria-autocomplete="list"
        aria-expanded={shown}
        aria-controls={shown ? listId : undefined}
        aria-activedescendant={shown && active >= 0 ? `${listId}-${active}` : undefined}
        className={cn(person && 'pl-10')}
        onClick={() => setOpen(true)}
        onChange={(e) => {
          onChange(e.target.value);
          setOpen(true);
          setActive(-1);
        }}
        onKeyDown={onKeyDown}
      />
      {shown && (
        <ul
          id={listId}
          role="listbox"
          aria-label={t('people.suggestions')}
          className="or-people-list absolute inset-x-0 top-full z-20 m-0 mt-1.5 list-none rounded-2xl border border-default bg-surface-2 p-1 shadow-elev-2"
        >
          {found.map((m, i) => (
            <li
              key={m.user_id}
              id={`${listId}-${i}`}
              role="option"
              aria-selected={m.user_id === person?.id}
              // Keeps the focus in the field, so the click lands before the blur.
              onMouseDown={(e) => e.preventDefault()}
              onMouseEnter={() => setActive(i)}
              onClick={() => pick(m.email)}
              className={cn(
                'flex cursor-pointer items-center gap-2.5 rounded-xl px-2 py-1.5 text-sm text-fg-primary',
                i === active && 'bg-surface-3',
              )}
            >
              <UserAvatar
                userId={m.user_id}
                name={m.full_name || m.email}
                hasAvatar={m.has_avatar}
                size={24}
              />
              <span className="min-w-0">
                <span className="block truncate">{m.full_name || m.email}</span>
                {m.full_name && (
                  <span className="block truncate text-2xs text-fg-muted">{m.email}</span>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
