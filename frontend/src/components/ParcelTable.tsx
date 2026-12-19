import type { Parcel } from '../types'
import StatusChanger from './StatusChanger'

type Props = {
  parcels: Parcel[]
  onStatusChanged: (parcel: Parcel) => void
  onError: (message: string) => void
}

// แสดงวันที่ตามรูปแบบเครื่องผู้ใช้ เช่น 19/12/2026 22:05
function formatDate(value: string): string {
  return new Date(value).toLocaleString()
}

function ParcelTable({ parcels, onStatusChanged, onError }: Props) {
  if (parcels.length === 0) {
    return <p className="muted">No parcels found.</p>
  }

  return (
    <table>
      <thead>
        <tr>
          <th>ID</th>
          <th>Tracking number</th>
          <th>Sender</th>
          <th>Receiver</th>
          <th>Destination</th>
          <th>Status</th>
          <th>Updated at</th>
          <th>Change status</th>
        </tr>
      </thead>
      <tbody>
        {parcels.map((parcel) => (
          <tr key={parcel.id}>
            <td>{parcel.id}</td>
            <td>{parcel.tracking_number}</td>
            <td>{parcel.sender_name}</td>
            <td>{parcel.receiver_name}</td>
            <td>{parcel.destination}</td>
            <td>
              <span className={`badge badge-${parcel.status.toLowerCase()}`}>{parcel.status}</span>
            </td>
            <td>{formatDate(parcel.updated_at)}</td>
            <td>
              {/* key รวม status ด้วย: เมื่อสถานะเปลี่ยน React จะสร้าง component ใหม่
                  ทำให้ dropdown รีเซ็ตไปที่ตัวเลือกถัดไปที่ถูกต้อง */}
              <StatusChanger
                key={`${parcel.id}-${parcel.status}`}
                parcel={parcel}
                onChanged={onStatusChanged}
                onError={onError}
              />
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

export default ParcelTable
