// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// A person's avatar (#719): their uploaded picture when they have one, their
// initials on their profile colour otherwise (#1949). The picture is only ever read from this API — never from
// an address stored by a sign-up form or an identity provider.

import { useAvatarUrl } from '../features/profile/useProfile';
import { initialsOf, profileColor } from './people/people';

interface UserAvatarProps {
  userId?: string;
  name?: string;
  hasAvatar?: boolean;
  size?: number;
  className?: string;
  fallback?: string;
}

export function UserAvatar({
  userId,
  name,
  hasAvatar = false,
  size = 30,
  className = '',
  fallback,
}: UserAvatarProps) {
  const src = useAvatarUrl(userId, hasAvatar);
  const color = src ? undefined : profileColor(userId);
  return (
    <div
      // Somebody without an account has no colour: a neutral disc.
      className={`rounded-full flex items-center justify-center font-medium shrink-0 overflow-hidden ${
        color ? 'text-fg-on-solid' : 'text-fg-secondary bg-surface-3 border border-border-default'
      } ${className}`}
      style={{
        background: color,
        width: size,
        height: size,
        // Two letters do not fit a small disc at a size anyone can read.
        fontSize: Math.max(10, Math.round(size * 0.4)),
      }}
      aria-hidden="true"
    >
      {src ? (
        <img src={src} alt="" className="w-full h-full object-cover" />
      ) : (
        initialsOf(name, fallback).slice(0, size < 24 ? 1 : 2)
      )}
    </div>
  );
}
