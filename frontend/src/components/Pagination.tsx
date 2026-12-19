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
    <div className="pagination">
      <button type="button" onClick={() => onPageChange(page - 1)} disabled={disabled || page <= 1}>
        Previous
      </button>
      <span>
        Page {page} of {lastPage} ({total} parcels)
      </span>
      <button type="button" onClick={() => onPageChange(page + 1)} disabled={disabled || page >= lastPage}>
        Next
      </button>
    </div>
  )
}

export default Pagination
