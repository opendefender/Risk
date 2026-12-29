// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// One line of the "To do" queue (#1333): what kind of item it is, its title,
// one line of detail and its action. Nothing is truncated: on a narrow screen
// the parts stack and wrap, so a security deadline is always readable.

import type { HTMLAttributes, ReactNode } from 'react';

interface QueueRowProps extends Omit<HTMLAttributes<HTMLDivElement>, 'title'> {
  tag: ReactNode;
  /** Text colour of the tag. The tag's words carry the meaning, not the colour. */
  tagClassName?: string;
  title: ReactNode;
  titleId?: string;
  detail?: ReactNode;
  actions: ReactNode;
  'data-testid'?: string;
  'data-mfa-state'?: string;
}

export function QueueRow({
  tag,
  tagClassName = 'text-ink-soft',
  title,
  titleId,
  detail,
  actions,
  className = '',
  ...rest
}: QueueRowProps) {
  return (
    <div
      className={`flex flex-col sm:flex-row sm:items-center gap-0.5 sm:gap-4 px-5 py-3 sm:py-2 min-h-12 ${className}`}
      {...rest}
    >
      <div className={`text-xs sm:w-24 shrink-0 ${tagClassName}`}>{tag}</div>
      <div className="flex-1 min-w-0">
        <div id={titleId} className="text-[13px] leading-[18px] font-medium text-ink break-words">
          {title}
        </div>
        {detail ? <div className="text-xs text-ink-muted break-words">{detail}</div> : null}
      </div>
      {/* Finger-sized on a phone, where the actions sit under the text. */}
      <div className="flex flex-wrap items-center gap-2 shrink-0 max-sm:pt-1.5 max-sm:[&>*]:h-10 max-sm:[&>*:not([aria-label])]:px-4">
        {actions}
      </div>
    </div>
  );
}
