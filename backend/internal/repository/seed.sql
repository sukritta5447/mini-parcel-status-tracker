-- พัสดุตัวอย่าง 10 รายการ ครบทุกสถานะ
-- WHERE NOT EXISTS: ใส่เฉพาะตอนตารางยังว่าง restart แล้วจะไม่เพิ่มซ้ำ และไม่ทับข้อมูลที่ผู้ใช้สร้างเอง
-- เวลาสร้างย้อนหลังต่างกัน เพื่อให้ลำดับในตาราง (ใหม่สุดก่อน) ดูเหมือนข้อมูลจริง

INSERT INTO parcels (tracking_number, sender_name, receiver_name, destination, status, created_at, updated_at)
SELECT tracking_number, sender_name, receiver_name, destination, status,
       now() - age, now() - age + progress
FROM (VALUES
    ('TH100000001', 'Somchai Jaidee',    'Malee Srisuk',     'Chiang Mai', 'DELIVERED', interval '6 days',   interval '3 days'),
    ('TH100000002', 'Napat Wongsa',      'Kittipong Chan',   'Phuket',     'DELIVERED', interval '5 days',   interval '2 days'),
    ('TH100000003', 'Araya Boonmee',     'Somsri Thongdee',  'Khon Kaen',  'CANCELLED', interval '4 days',   interval '1 hour'),
    ('TH100000004', 'Pimchanok Rakdee',  'Anan Saetang',     'Hat Yai',    'SHIPPED',   interval '3 days',   interval '1 day'),
    ('TH100000005', 'Thanawat Meesuk',   'Wilai Phromma',    'Udon Thani', 'SHIPPED',   interval '2 days',   interval '20 hours'),
    ('TH100000006', 'Suda Kaewmanee',    'Prasert Ruangrit', 'Nakhon Ratchasima', 'PACKED', interval '1 day', interval '5 hours'),
    ('TH100000007', 'Chaiwat Inthara',   'Ratana Siriwan',   'Pattaya',    'PACKED',    interval '20 hours', interval '2 hours'),
    ('TH100000008', 'Kanya Srisawat',    'Boonchu Kaewta',   'Bangkok',    'PENDING',   interval '6 hours',  interval '0'),
    ('TH100000009', 'Wichai Pongsak',    'Nittaya Suwan',    'Ayutthaya',  'PENDING',   interval '3 hours',  interval '0'),
    ('TH100000010', 'Orawan Chaiyo',     'Somkiat Jitdee',   'Hua Hin',    'PENDING',   interval '30 minutes', interval '0')
) AS sample (tracking_number, sender_name, receiver_name, destination, status, age, progress)
WHERE NOT EXISTS (SELECT 1 FROM parcels);
