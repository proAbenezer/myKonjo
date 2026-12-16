import { useEffect, useRef, useState } from 'react'
import { CheckIcon, ChevronDownIcon } from './Icons'

type Props<T extends string> = {
  value: T
  options: readonly T[]
  onChange: (value: T) => void
  label?: string
}

/** A compact pill dropdown, replacing the native select which cannot be styled
 * consistently across browsers and renders an OS menu. */
export default function ModeSelect<T extends string>({
  value,
  options,
  onChange,
  label = 'Mood',
}: Props<T>) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    if (!open) return
    function onPointerDown(event: MouseEvent) {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) {
        setOpen(false)
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('mousedown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  return (
    <div className="mode-select" ref={rootRef}>
      <button
        type="button"
        className="mode-trigger"
        aria-haspopup="listbox"
        aria-expanded={open}
        onClick={() => setOpen((v) => !v)}
      >
        <span className="mode-label">{label}</span>
        <span className="mode-value">{value}</span>
        <ChevronDownIcon size={14} className={open ? 'chevron open' : 'chevron'} />
      </button>

      {open && (
        <div className="mode-menu" role="listbox" aria-label={label}>
          {options.map((option) => {
            const selected = option === value
            return (
              <button
                key={option}
                type="button"
                role="option"
                aria-selected={selected}
                className={selected ? 'mode-option selected' : 'mode-option'}
                onClick={() => {
                  onChange(option)
                  setOpen(false)
                }}
              >
                <span>{option}</span>
                {selected && <CheckIcon size={14} />}
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}
