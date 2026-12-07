type Props = {
  publishedAt: string | null
}

export function PostStatus({ publishedAt }: Props) {
  return (
    <span
      className={`inline-flex shrink-0 items-center gap-1.5 rounded-sm border px-1.5 py-0.5 text-xs font-medium ${
        publishedAt
          ? 'border-green-600/40 bg-green-50 text-green-700'
          : 'border-border bg-muted text-muted-foreground'
      }`}
    >
      <span aria-hidden="true" className="size-1.5 rounded-full bg-current" />
      {publishedAt ? 'Published' : 'Draft'}
    </span>
  )
}
