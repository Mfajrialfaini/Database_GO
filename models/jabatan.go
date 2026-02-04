package models

type Jabatan struct {
	ID_Jabatan   uint   `gorm:"primaryKey;autoIncrement" json:"id_jabatan"`
	Nama_Jabatan string `gorm:"type:varchar(255);not null" json:"nama_jabatan"`
}

// Mengarahkan ke nama tabel yang benar di MySQL
func (Jabatan) TableName() string {
	return "jabatan"
}