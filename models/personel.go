package models

type Personel struct {
	ID_Personel   uint   `gorm:"primaryKey;autoIncrement" json:"id_personel"`
	Nama_Personel string `gorm:"type:varchar(255);not null" json:"nama_personel"`
	NRP_Personel  int    `gorm:"not null" json:"nrp_personel"`
	ID_Jabatan    uint   `gorm:"not null" json:"id_jabatan"`
	No_Telp       int    `json:"no_telp"`
	ID_Role       uint   `gorm:"not null" json:"id_role"`
	// Relasi ke tabel Jabatan
	Jabatan Jabatan `gorm:"foreignKey:ID_Jabatan;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"jabatan"`
}

func (Personel) TableName() string {
	return "personel"
}
