import { createColumnHelper } from '@tanstack/react-table'
import type { DataTableFeatures } from '@/components/data-table-features'
import type { PostSummary } from '@/api/listPosts'
import { Link } from '@tanstack/react-router'

const columnHelper = createColumnHelper<DataTableFeatures, PostSummary>()

const dateFormat = new Intl.DateTimeFormat(undefined, {
  dateStyle: 'medium',
  timeStyle: 'short',
})

export const columns = columnHelper.columns([
  columnHelper.accessor('title', {
    header: 'Title',
    cell: (info) => (
      <Link
        to="/posts/$id"
        params={{ id: info.row.original.id }}
        className="font-medium hover:underline"
      >
        {info.getValue()}
      </Link>
    ),
  }),
  columnHelper.accessor('slug', { header: 'Slug' }),
  columnHelper.accessor((post) => (post.published_at ? 'Published' : 'Draft'), {
    id: 'status',
    header: 'Status',
  }),
  columnHelper.accessor('tags', {
    header: 'Tags',
    cell: (info) => info.getValue().join(', '),
  }),
  columnHelper.accessor('updated_at', {
    header: 'Updated',
    cell: (info) => dateFormat.format(new Date(info.getValue())),
  }),
])
