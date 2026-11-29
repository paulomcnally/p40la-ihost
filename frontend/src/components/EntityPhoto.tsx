import { useEffect, useState } from 'react'
import { Icon } from './Icons'

export default function EntityPhoto({
  src,
  icon,
  alt,
}: {
  src: string | null
  icon: string
  alt: string
}) {
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    setFailed(false)
  }, [src])

  if (!src || failed) {
    return (
      <div className="flex h-full w-full items-center justify-center bg-gradient-to-br from-primary/15 via-primary/5 to-bg text-primary/70">
        <Icon name={icon} className="h-12 w-12" />
      </div>
    )
  }

  return (
    <img
      src={src}
      alt={alt}
      loading="lazy"
      onError={() => setFailed(true)}
      className="h-full w-full object-cover"
    />
  )
}
