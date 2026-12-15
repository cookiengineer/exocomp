package sidebar

type Entry struct {
	ID       string
	Title    string
	Detail   string
	Status   string
	Selected bool
	Tone     Tone
}
