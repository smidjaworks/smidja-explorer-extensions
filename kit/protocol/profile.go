package protocol

// GivenFile is a file as the explorer profile gives it, with the parts the
// extensions here read: the facts and, with file.sources, where it came
// from.
type GivenFile struct {
	Ref      int64     `json:"ref"`
	Kind     string    `json:"kind"`
	Name     string    `json:"name,omitempty"`
	Path     string    `json:"path,omitempty"`
	Held     bool      `json:"held,omitempty"`
	Origin   *Origin   `json:"origin,omitempty"`
	Sources  *Sources  `json:"sources,omitempty"`
	Sidecars []Sidecar `json:"sidecars,omitempty"`
}

// Origin is what Windows recorded when the file was downloaded: the host
// it came from and the page it was saved from (the referrer).
type Origin struct {
	Host     string `json:"host,omitempty"`
	Referrer string `json:"referrer,omitempty"`
}

// Sources is the public Sources shape: the address a file was saved from
// and the settled posts.
type Sources struct {
	Origin string `json:"origin,omitempty"`
	Posts  []Post `json:"posts,omitempty"`
}

// Post is a page on a site a file is linked to.
type Post struct {
	Site string `json:"site"`
	URL  string `json:"url,omitempty"`
}

// Sidecar is one sidecar file's parsed facts.
type Sidecar struct {
	Name    string `json:"name"`
	Site    string `json:"site,omitempty"`
	PostURL string `json:"postURL,omitempty"`
}

// FilesCommand is files.command's request data. For scope folder the app
// gives the folder's files in batches, one call each.
type FilesCommand struct {
	Command string      `json:"command"`
	Scope   string      `json:"scope"`
	Files   []GivenFile `json:"files"`
	Folder  *Folder     `json:"folder,omitempty"`
	Batch   *Batch      `json:"batch,omitempty"`
}

// Folder is the folder a folder command runs on.
type Folder struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Files int    `json:"files,omitempty"`
}

// Batch says which part of a folder's files a call gives: Index from 1 to
// Count, Run the same for every batch of one run of the command.
type Batch struct {
	Run   string `json:"run"`
	Index int    `json:"index"`
	Count int    `json:"count"`
}

// Last is whether this is a run's last batch; a call with no batch is a
// whole run.
func (b *Batch) Last() bool { return b == nil || b.Index >= b.Count }

// Action is the core action's request data.
type Action struct {
	Place  string         `json:"place"`
	View   string         `json:"view"`
	Action string         `json:"action"`
	Values map[string]any `json:"values,omitempty"`
	Refs   []int64        `json:"refs,omitempty"`
	State  string         `json:"state,omitempty"`
}

// CommandReply is files.command's reply.
type CommandReply struct {
	Toast *Toast    `json:"toast,omitempty"`
	Tags  *TagWrite `json:"tags,omitempty"`
	View  *View     `json:"view,omitempty"`
}

// ActionReply is action's reply.
type ActionReply struct {
	Close bool      `json:"close,omitempty"`
	Toast *Toast    `json:"toast,omitempty"`
	Tags  *TagWrite `json:"tags,omitempty"`
}

// Toast is the app's toast with the tool's text.
type Toast struct {
	Text string `json:"text"`
}

// TagWrite adds tags by name to files the call named.
type TagWrite struct {
	Add []TagPair `json:"add"`
}

// TagPair is files and the names to add to each.
type TagPair struct {
	Refs  []int64  `json:"refs"`
	Names []string `json:"names"`
}

// View is a view the app draws, in a place or a dialog.
type View struct {
	ID     string `json:"id"`
	Title  string `json:"title,omitempty"`
	State  string `json:"state,omitempty"`
	Blocks []any  `json:"blocks"`
}

// ListBlock is the core list block.
type ListBlock struct {
	Type  string     `json:"type"`
	ID    string     `json:"id,omitempty"`
	Items []ListItem `json:"items"`
}

// ListItem is one row of a list.
type ListItem struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Detail string  `json:"detail,omitempty"`
	Ref    int64   `json:"ref,omitempty"`
	Status *Status `json:"status,omitempty"`
}

// Status is a tone and a short text.
type Status struct {
	Tone string `json:"tone"`
	Text string `json:"text"`
}

// TextBlock is the core text block.
type TextBlock struct {
	Type  string `json:"type"`
	Text  string `json:"text"`
	Muted bool   `json:"muted,omitempty"`
}

// NoticeBlock is the core notice block.
type NoticeBlock struct {
	Type string `json:"type"`
	Tone string `json:"tone"`
	Text string `json:"text"`
}

// ActionsBlock is a row of buttons.
type ActionsBlock struct {
	Type  string       `json:"type"`
	Align string       `json:"align,omitempty"`
	Items []ActionItem `json:"items"`
}

// ActionItem is one button.
type ActionItem struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Variant string `json:"variant,omitempty"`
}
