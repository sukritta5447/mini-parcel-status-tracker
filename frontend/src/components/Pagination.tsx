type Props = {
  page: number
  totalPages: number
  total: number
  disabled: boolean
  onPageChange: (page: number) => void
}

function Pagination({ page, totalPages, total, disabled, onPageChange }: Props) {
  // ถ้าไม่มีข้อมูลเลย backend ส่ง total_pages = 0 มา ให้แสดงเป็น 1 หน้าแทน
  const lastPage = Math.max(totalPages, 1)

  return (
    <nav className="pagination" aria-label="Pages">
      <p className="pagination-count">
        {total} {total === 1 ? 'parcel' : 'parcels'} · page {page} of {lastPage}
      </p>
      <div className="pagination-buttons">
        <button
          type="button"
          className="button button-quiet"
          onClick={() => onPageChange(page - 1)}
          disabled={disabled || page <= 1}
        >
          Previous
        </button>
        <button
          type="button"
          className="button button-quiet"
          onClick={() => onPageChange(page + 1)}
          disabled={disabled || page >= lastPage}
        >
          Next
        </button>
      </div>
    </nav>
  )
}

export default Pagination
