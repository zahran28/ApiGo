-- Add new settings for Biteship and Store Identity
INSERT INTO store_settings (key, value, label, "group", type, description) VALUES
('store_contact_name', 'Manager Zaza', 'Nama Kontak Pengirim (Biteship)', 'identity', 'text', 'Nama person yang akan muncul di label pengiriman sebagai pengirim'),
('store_contact_phone', '08123456789', 'No. Telepon Pengirim (Biteship)', 'identity', 'text', 'Nomor telepon pengirim untuk koordinasi kurir'),
('store_contact_email', 'warehouse@zaza.com', 'Email Warehouse', 'identity', 'text', 'Email warehouse untuk notifikasi Biteship'),
('store_postal_code', '12440', 'Kode Pos Gudang', 'identity', 'text', 'Kode pos asal pengiriman untuk hitung ongkir'),
('store_area_id', 'IDNP3CL10DT41', 'Biteship Area ID', 'identity', 'text', 'ID Area Biteship untuk lokasi akurat (IDNP...)'),
('store_latitude', '-6.200000', 'Latitude Gudang', 'identity', 'text', 'Koordinat Lintang untuk pickup point'),
('store_longitude', '106.816666', 'Longitude Gudang', 'identity', 'text', 'Koordinat Bujur untuk pickup point'),
('store_gmaps_iframe', '', 'Google Maps Embed URL', 'identity', 'textarea', 'URL src dari embed google maps (https://www.google.com/maps/embed?...)')
ON CONFLICT (key) DO NOTHING;
