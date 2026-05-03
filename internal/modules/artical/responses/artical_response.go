package responses

import (
	"fmt"

	ArticleModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"
	UserResponses "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/responses"
)

type Artical struct {
	ID        uint               `json:"id"`
	Title     string             `json:"title"`
	Image     string             `json:"image"`
	Content   string             `json:"content"`
	CreatedAt string             `json:"created_at"`
	User      UserResponses.User `json:"author"`
}

type Articals struct {
	Data []Artical `json:"data"`
}

func ToArtical(artical ArticleModel.Artical) Artical {
	return Artical{
		ID:        artical.ID,
		Title:     artical.Title,
		Content:   artical.Content,
		Image:     fmt.Sprintf("https://ui-avatars.com/api/?name=%s", artical.User.Name),
		CreatedAt: fmt.Sprintf("%d/%02d/%02d", artical.CreatedAt.Year(), artical.CreatedAt.Month(), artical.CreatedAt.Day()),
		User:      UserResponses.ToUser(artical.User),
	}
}

func ToArticals(articals []ArticleModel.Artical) Articals {
	var response Articals

	for _, artical := range articals {
		response.Data = append(response.Data, ToArtical(artical))
	}

	return response
}
