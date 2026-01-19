import { forwardRef, HTMLAttributes } from 'react';
import clsx from 'clsx';

export interface StatusIndicatorProps extends HTMLAttributes<HTMLDivElement> {
  status: 'online' | 'offline' | 'warning' | 'updating' | 'idle';
  size?: 'sm' | 'md' | 'lg';
  pulse?: boolean;
  label?: string;
}

export const StatusIndicator = forwardRef<HTMLDivElement, StatusIndicatorProps>(
  ({ status, size = 'md', pulse = true, label, className, ...props }, ref) => {
    const colors = {
      online: 'bg-emerald-400',
      offline: 'bg-slate-500',
      warning: 'bg-amber-400',
      updating: 'bg-cyan-400',
      idle: 'bg-slate-400',
    };

    const pulseColors = {
      online: 'bg-emerald-400/50',
      offline: 'bg-slate-500/50',
      warning: 'bg-amber-400/50',
      updating: 'bg-cyan-400/50',
      idle: 'bg-slate-400/50',
    };

    const sizes = {
      sm: 'w-2 h-2',
      md: 'w-2.5 h-2.5',
      lg: 'w-3 h-3',
    };

    return (
      <div ref={ref} className={clsx('flex items-center gap-2', className)} {...props}>
        <span className="relative flex">
          {pulse && status !== 'offline' && status !== 'idle' && (
            <span
              className={clsx(
                'absolute inline-flex h-full w-full rounded-full opacity-75 animate-ping',
                pulseColors[status]
              )}
            />
          )}
          <span
            className={clsx('relative inline-flex rounded-full', sizes[size], colors[status])}
          />
        </span>
        {label && (
          <span className="text-sm text-slate-400 capitalize">{label || status}</span>
        )}
      </div>
    );
  }
);

StatusIndicator.displayName = 'StatusIndicator';
