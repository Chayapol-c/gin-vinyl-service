package album

type AlbumStorage struct {
	ID     string  `json:"id" binding:"required"`
	Title  string  `json:"title" binding:"required,min=1,max=100"`
	Artist string  `json:"artist" binding:"required,min=1,max=100"`
	Price  float64 `json:"price" binding:"required,gt=0"`
}
