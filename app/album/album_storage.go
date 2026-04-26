package album

type ArtistStorage struct {
	ID   string `json:"id" gorm:"primaryKey"`
	Name string `json:"name" binding:"required,min=1,max=100"`
}

type AlbumStorage struct {
	ID       string        `json:"id" gorm:"primaryKey"`
	Title    string        `json:"title" binding:"required"`
	ArtistID string        `json:"artist_id" binding:"required"`
	Artist   ArtistStorage `json:"artist" gorm:"foreignKey:ArtistID"`
	Price    float64       `json:"price" binding:"required,gt=0"`
}
