package favorite

type FavoriteApp struct {
	favorites FavoriteRepo
}

func NewFavoriteApp(favorites FavoriteRepo) *FavoriteApp {
	return &FavoriteApp{favorites: favorites}
}
