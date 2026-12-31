// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: Apache-2.0

import { forwardRef, useCallback, useRef, type HTMLAttributes } from 'react';
import { cn } from './cn';
import { useExitGhost } from './useExitGhost';

/**
 * The surface of a popover, a listbox or a tooltip: grows in from 0.97 and fades
 * out when it leaves (`.or-pop` in index.css). Mount it only while the layer is
 * open. It animates `scale`, never `transform`, which floating-ui uses to place it.
 */
export const PopLayer = forwardRef<HTMLDivElement, HTMLAttributes<HTMLDivElement>>(
  function PopLayer({ className, ...rest }, ref) {
    const own = useRef<HTMLDivElement | null>(null);
    const attach = useCallback(
      (node: HTMLDivElement | null) => {
        own.current = node;
        if (typeof ref === 'function') ref(node);
        else if (ref) ref.current = node;
      },
      [ref],
    );
    useExitGhost(own, true);
    return <div ref={attach} className={cn('or-pop', className)} {...rest} />;
  },
);
