import React from 'react'

export type IconName =
  | 'logo'
  | 'home'
  | 'zap'
  | 'pencil'
  | 'star'
  | 'star-filled'
  | 'bar-chart'
  | 'triangle'
  | 'layers'
  | 'divide'
  | 'plus-circle'
  | 'user'
  | 'users'
  | 'arrow-left'
  | 'arrow-right'
  | 'log-out'
  | 'alert-triangle'
  | 'building'
  | 'check-circle'
  | 'trophy'
  | 'rocket'
  | 'clock'
  | 'book'
  | 'award'
  | 'settings'
  | 'bell'
  | 'sparkles'
  | 'target'
  | 'refresh'
  | 'grid'

// Maps our icon names to local icons8 Fluency PNGs (public/icons/)
const icons8: Record<IconName, string> = {
  logo:             '/icons/logo.png',
  home:             '/icons/home.png',
  zap:              '/icons/zap.png',
  pencil:           '/icons/pencil.png',
  star:             '/icons/star.png',
  'star-filled':    '/icons/star-filled.png',
  'bar-chart':      '/icons/bar-chart.png',
  triangle:         '/icons/triangle.png',
  layers:           '/icons/layers.png',
  divide:           '/icons/divide.png',
  'plus-circle':    '/icons/plus-circle.png',
  user:             '/icons/user.png',
  users:            '/icons/users.png',
  'arrow-left':     '/icons/arrow-left.png',
  'arrow-right':    '/icons/arrow-right.png',
  'log-out':        '/icons/log-out.png',
  'alert-triangle': '/icons/alert-triangle.png',
  building:         '/icons/building.png',
  'check-circle':   '/icons/check-circle.png',
  trophy:           '/icons/trophy.png',
  rocket:           '/icons/rocket.png',
  clock:            '/icons/clock.png',
  book:             '/icons/book.png',
  award:            '/icons/award.png',
  settings:         '/icons/settings.png',
  bell:             '/icons/bell.png',
  sparkles:         '/icons/sparkles.png',
  target:           '/icons/target.png',
  refresh:          '/icons/refresh.png',
  grid:             '/icons/grid.png',
}

interface IconProps {
  name: IconName
  size?: number | string
  className?: string
  style?: React.CSSProperties
}

export function Icon({ name, size = 20, className = '', style }: IconProps) {
  const src = icons8[name]
  return (
    <img
      src={src}
      alt={name}
      width={size}
      height={size}
      className={className}
      style={{ display: 'inline-block', verticalAlign: 'middle', ...style }}
      aria-hidden="true"
    />
  )
}
