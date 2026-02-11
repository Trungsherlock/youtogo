package youtube

type Video struct {
	ID 			string	`json:"id"`
	Title 		string	`json:"title"`
	Channel 	string	`json:"channel"`
	Description string	`json:"description"`
}