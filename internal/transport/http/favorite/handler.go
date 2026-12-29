package favorite

type FavoriteHandler struct {
	favoriteApp FavoriteApp
}

func NewFavoriteHandler(favoriteApp FavoriteApp) *FavoriteHandler {
	return &FavoriteHandler{favoriteApp: favoriteApp}
}
