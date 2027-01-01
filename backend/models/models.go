package models

type User struct {
	IDUser   int64  `json:"id_user"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

type Pengantin struct {
	ID                  int64  `json:"id"`
	IDUser              int64  `json:"id_user"`
	CalonPengantinPria   string `json:"calon_pengantin_pria"`
	CalonPengantinWanita string `json:"calon_pengantin_wanita"`
	TanggalPernikahan   string `json:"tanggal_pernikahan"`
	Lokasi              string `json:"Lokasi"` // frontend uses 'Lokasi' with uppercase L
}

type Tamu struct {
	ID         int64  `json:"id"`
	IDUser     int64  `json:"id_user"`
	NamaTamu   string `json:"nama_tamu"`
	Kategori   string `json:"kategori"`
	Kontak     string `json:"kontak"`
	Konfirmasi string `json:"konfirmasi"`
}

type Transaksi struct {
	IDTransaksi int64   `json:"id_transaksi"`
	IDUser      int64   `json:"id_user"`
	Tanggal     string  `json:"tanggal"`
	Keterangan  string  `json:"Keterangan"` // frontend uses 'Keterangan'
	Kategori    string  `json:"Kategori"`   // frontend uses 'Kategori'
	KreditDebit float64 `json:"Kredit_Debit"`
}

type TabunganGoal struct {
	IDUser         int64   `json:"id_user"`
	TargetTabungan float64 `json:"target_tabungan"`
}

type Rencana struct {
	ID           int64  `json:"id"`
	IDUser       int64  `json:"id_user"`
	TugasRencana string `json:"TugasRencana"` // frontend uses 'TugasRencana'
	TglDeadline  string `json:"tgl_deadline"`
	Status       string `json:"status"` // 'selesai' | 'pending'
}

type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Token   string      `json:"token,omitempty"`
	User    interface{} `json:"user,omitempty"`
}
