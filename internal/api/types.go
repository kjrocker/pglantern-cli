package api

// Response structs decode only the fields the table renderers show; --json
// bypasses these entirely and prints the raw body.

// Page is the keyset-paginated collection envelope. Non-paginated endpoints
// decode into it too — the cursors just stay nil.
type Page[T any] struct {
	Data       []T     `json:"data"`
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
}

// Item is the single-resource envelope.
type Item[T any] struct {
	Data T `json:"data"`
}

type List struct {
	Name      string     `json:"name"`
	ShortDesc string     `json:"short_desc"`
	Active    bool       `json:"active"`
	Stats     *ListStats `json:"stats"`
}

type ListStats struct {
	MessageCount  int     `json:"message_count"`
	LastMessageAt *string `json:"last_message_at"`
}

type Sender struct {
	ID          int    `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type MessageSummary struct {
	MessageID     string  `json:"message_id"`
	Subject       string  `json:"subject"`
	SentAt        string  `json:"sent_at"`
	FromRaw       string  `json:"from_raw"`
	HasAttachment bool    `json:"has_attachment"`
	ThreadID      string  `json:"thread_id"`
	ArchiveURL    string  `json:"archive_url"`
	HTMLURL       string  `json:"html_url"`
	Sender        *Sender `json:"sender"`
}

type AttachmentRef struct {
	ID          int          `json:"id"`
	Filename    string       `json:"filename"`
	ContentType string       `json:"content_type"`
	IsPatch     bool         `json:"is_patch"`
	Patch       *PatchSeries `json:"patch"` // nil unless IsPatch
}

type MessageFull struct {
	MessageSummary
	ToRaw       string          `json:"to_raw"`
	CcRaw       string          `json:"cc_raw"`
	BodyText    string          `json:"body_text"`
	Attachments []AttachmentRef `json:"attachments"`
}

type Ref struct {
	RefType     string  `json:"ref_type"`
	Value       string  `json:"value"`
	ResolvedSHA *string `json:"resolved_sha"`
	DocURL      string  `json:"doc_url"`
}

type Release struct {
	Branch   string `json:"branch"`
	FirstTag string `json:"first_tag"`
}

type CommitSummary struct {
	SHA         string    `json:"sha"`
	Subject     string    `json:"subject"`
	AuthorName  string    `json:"author_name"`
	AuthorEmail string    `json:"author_email"`
	CommittedAt string    `json:"committed_at"`
	AuthoredAt  string    `json:"authored_at"`
	ArchiveURL  string    `json:"archive_url"`
	HTMLURL     string    `json:"html_url"`
	Releases    []Release `json:"releases"`
	Sources     []string  `json:"sources"` // only on /messages/:b64id/commits
}

type CommitFile struct {
	Path       string `json:"path"`
	ChangeType string `json:"change_type"`
	Additions  int    `json:"additions"`
	Deletions  int    `json:"deletions"`
}

type Trailer struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type CommitFull struct {
	CommitSummary
	Body           string       `json:"body"`
	CommitterName  string       `json:"committer_name"`
	CommitterEmail string       `json:"committer_email"`
	Trailers       []Trailer    `json:"trailers"`
	Files          []CommitFile `json:"files"`
}

type CommitGroup struct {
	Subject string          `json:"subject"`
	Commits []CommitSummary `json:"commits"`
}

type CommitThread struct {
	Commit  CommitSummary `json:"commit"`
	Threads []struct {
		ThreadID string           `json:"thread_id"`
		Messages []MessageSummary `json:"messages"`
	} `json:"threads"`
	UnresolvedRefs []struct {
		Source       string `json:"source"`
		RefMessageID string `json:"ref_message_id"`
	} `json:"unresolved_refs"`
}

type SenderStats struct {
	MessageCount   int     `json:"message_count"`
	FirstMessageAt *string `json:"first_message_at"`
	FirstMessageID *string `json:"first_message_id"`
	LastMessageAt  *string `json:"last_message_at"`
	LastMessageID  *string `json:"last_message_id"`
}

type SenderSummary struct {
	ID          int          `json:"id"`
	Email       string       `json:"email"`
	DisplayName string       `json:"display_name"`
	Stats       *SenderStats `json:"stats"`
}

type MessagePreview struct {
	MessageID string `json:"message_id"`
	Subject   string `json:"subject"`
	SentAt    string `json:"sent_at"`
}

// SenderIdentity lists every sender id whose display name folds to the same
// identity key — one person's addresses, for sender_id[] / participant_id[].
type SenderIdentity struct {
	Key       string `json:"key"`
	SenderIDs []int  `json:"sender_ids"`
}

type SenderFull struct {
	SenderSummary
	Identity *SenderIdentity  `json:"identity"`
	Roles    []string         `json:"roles"`
	Messages []MessagePreview `json:"messages"`
}

type ThreadStarter struct {
	MessageID string  `json:"message_id"`
	Subject   string  `json:"subject"`
	SentAt    *string `json:"sent_at"`
	Sender    *Sender `json:"sender"`
}

type ThreadSummary struct {
	ThreadID         string         `json:"thread_id"`
	Subject          string         `json:"subject"`
	MessageCount     int            `json:"message_count"`
	ParticipantCount int            `json:"participant_count"`
	AttachmentCount  int            `json:"attachment_count"`
	PatchCount       int            `json:"patch_count"`
	StartedAt        string         `json:"started_at"`
	LastActivityAt   string         `json:"last_activity_at"`
	LastMessageID    *string        `json:"last_message_id"`
	Starter          *ThreadStarter `json:"starter"`
}

type AttachmentRow struct {
	ID            int     `json:"id"`
	Filename      string  `json:"filename"`
	ContentType   string  `json:"content_type"`
	Size          int     `json:"size"`
	MessageID     *string `json:"message_id"`
	MessageSentAt *string `json:"message_sent_at"`
	IsPatch       bool    `json:"is_patch"`
}

type PatchFile struct {
	Path      string `json:"path"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

// PatchSeries is a patch's format and series position: the inline `patch`
// object on a full message's attachments, and the head of /attachments/{id}/patch.
type PatchSeries struct {
	Format        string `json:"format"`
	SeriesVersion *int   `json:"series_version"`
	SeriesSeq     *int   `json:"series_seq"`
	Subject       string `json:"subject"`
}

type Patch struct {
	PatchSeries
	Files []PatchFile `json:"files"`
}

type ActivityRow struct {
	Kind       string `json:"kind"`
	ActivityAt string `json:"activity_at"`
	SHA        string `json:"sha"`
	MessageID  string `json:"message_id"`
	Subject    string `json:"subject"`
}

type MinorRelease struct {
	Tag        string  `json:"tag"`
	Minor      int     `json:"minor"`
	ReleasedOn *string `json:"released_on"`
}

type Major struct {
	Major      string         `json:"major"`
	DocSlug    string         `json:"doc_slug"`
	ReleasedOn *string        `json:"released_on"`
	EolOn      *string        `json:"eol_on"`
	Releases   []MinorRelease `json:"releases"`
}

type Guc struct {
	Name      string `json:"name"`
	Vartype   string `json:"vartype"`
	BootVal   string `json:"boot_val"`
	Context   string `json:"context"`
	Category  string `json:"category"`
	ShortDesc string `json:"short_desc"`
}

type GucCatalog struct {
	Major string `json:"major"`
	Gucs  []Guc  `json:"gucs"`
}

type GucChange struct {
	Name    string `json:"name"`
	Vartype string `json:"vartype"`
	From    string `json:"from"`
	To      string `json:"to"`
}

type GucDiff struct {
	Major          string      `json:"major"`
	ChangedSince   string      `json:"changed_since"`
	Added          []Guc       `json:"added"`
	Removed        []Guc       `json:"removed"`
	DefaultChanged []GucChange `json:"default_changed"`
	ContextChanged []GucChange `json:"context_changed"`
}

type DocPage struct {
	Title      *string `json:"title"`
	PageSlug   string  `json:"page_slug"`
	SgmlSource string  `json:"sgml_source"`
	URL        string  `json:"url"`
}

type DocPages struct {
	Major string    `json:"major"`
	Docs  []DocPage `json:"docs"`
}

// SeriesPoint is one bucket of an /analytics time series (messages, senders).
type SeriesPoint struct {
	Bucket      string `json:"bucket"`
	BucketStart string `json:"bucket_start"`
	Count       int    `json:"count"`
}

type TopSender struct {
	DisplayName  string `json:"display_name"`
	Email        string `json:"email"`
	MessageCount int    `json:"message_count"`
}

// SizeBucket is one band of the /analytics/thread-sizes distribution.
type SizeBucket struct {
	Bucket string `json:"bucket"`
	Count  int    `json:"count"`
}

// Watch is a saved alert. Params is left untyped because its keys vary by
// Type (thread → message_id, sender → sender_id, path → path, guc → name,
// query → q); the CLI renders them generically rather than modelling five
// shapes. Cadence is null on webhook watches, EndpointID null on email ones.
type Watch struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Params     map[string]any `json:"params"`
	Channel    string         `json:"channel"`
	EndpointID *string        `json:"endpoint_id"`
	Cadence    *string        `json:"cadence"`
	Active     bool           `json:"active"`
	InsertedAt string         `json:"inserted_at"`
	UpdatedAt  string         `json:"updated_at"`
}

// WebhookEndpoint is a delivery target a webhook watch can point at.
type WebhookEndpoint struct {
	ID         string  `json:"id"`
	URL        string  `json:"url"`
	Active     bool    `json:"active"`
	DisabledAt *string `json:"disabled_at"`
}

type ImportFile struct {
	Basename   string `json:"basename"`
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	SHA256     string `json:"sha256"`
	InsertedAt string `json:"inserted_at"`
}

// Commitfest is one row of /commitfests. EntryCounts maps status slug to the
// number of entries (statuses with none are absent; `moved` is included).
type Commitfest struct {
	ID          int            `json:"id"`
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	StatusLabel string         `json:"status_label"`
	Draft       bool           `json:"draft"`
	StartDate   string         `json:"start_date"`
	EndDate     string         `json:"end_date"`
	EntryCounts map[string]int `json:"entry_counts"`
	SourceURL   string         `json:"source_url"`
}

// CfEntry is one patch's stay in one commitfest.
type CfEntry struct {
	CfID        int     `json:"cf_id"`
	CfName      string  `json:"cf_name"`
	Status      string  `json:"status"`
	StatusLabel string  `json:"status_label"`
	EnteredAt   string  `json:"entered_at"`
	LeftAt      *string `json:"left_at"`
}

// CfPatchSummary is a commitfest patch with its current entry (nil if none).
// Entry is only set on /commitfests/:id/patches rows: the entry in that cf.
type CfPatchSummary struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Authors     []string `json:"authors"`
	LastEmailAt *string  `json:"last_email_at"`
	Current     *CfEntry `json:"current"`
	Entry       *CfEntry `json:"entry,omitempty"`
	SourceURL   string   `json:"source_url"`
}

// CfPatchThread is a thread a patch cites; ThreadID is nil when the cited
// message isn't in the archive.
type CfPatchThread struct {
	MessageID       string  `json:"message_id"`
	ThreadID        *string `json:"thread_id"`
	Subject         *string `json:"subject"`
	LatestMessageID *string `json:"latest_message_id"`
	LatestMessageAt *string `json:"latest_message_at"`
	HasAttachment   bool    `json:"has_attachment"`
}

// CfPatch is /cf-patches/:id: the summary plus history, threads and commits.
type CfPatch struct {
	CfPatchSummary
	History []CfEntry       `json:"history"`
	Threads []CfPatchThread `json:"threads"`
	Commits []CommitSummary `json:"commits"`
}

// Build links one patch message in a thread to its hackorum branch. pgLantern
// stores only this linkage; live CI status comes from APIURL on hackorum.dev.
// ImageTag is the thread's moving tag (latest build, once CI has run).
type Build struct {
	ID              int    `json:"id"`
	PatchMessageID  string `json:"patch_message_id"`
	BranchName      string `json:"branch_name"`
	TopicID         int    `json:"topic_id"`
	ImageTag        string `json:"image_tag"`
	HackorumURL     string `json:"hackorum_url"`
	GithubBranchURL string `json:"github_branch_url"`
	APIURL          string `json:"api_url"`
	FetchCommand    string `json:"fetch_command"`
}

// GrepMatch is one regex hit inside a patch. Path, HunkHeader, OldLine,
// NewLine and Sign are null for commit-message and patch-header lines.
type GrepMatch struct {
	Path       *string  `json:"path"`
	HunkHeader *string  `json:"hunk_header"`
	OldLine    *int     `json:"old_line"`
	NewLine    *int     `json:"new_line"`
	Sign       *string  `json:"sign"`
	Text       string   `json:"text"`
	Before     []string `json:"before"`
	After      []string `json:"after"`
}

// AttachmentGrepResponse is /attachments/:id/grep.
type AttachmentGrepResponse struct {
	Data struct {
		AttachmentID int         `json:"attachment_id"`
		Matches      []GrepMatch `json:"matches"`
	} `json:"data"`
	Meta struct {
		MatchCount int  `json:"match_count"`
		Truncated  bool `json:"truncated"`
	} `json:"meta"`
}

// PatchGrepPatch is one patch of a series with its matches.
type PatchGrepPatch struct {
	AttachmentID int         `json:"attachment_id"`
	Filename     string      `json:"filename"`
	SeriesSeq    *int        `json:"series_seq"`
	MessageID    string      `json:"message_id"`
	SentAt       string      `json:"sent_at"`
	Matches      []GrepMatch `json:"matches"`
}

// PatchGrepVersion groups the matching patches of one series version.
type PatchGrepVersion struct {
	SeriesVersion *int             `json:"series_version"`
	Patches       []PatchGrepPatch `json:"patches"`
}

// PatchGrepResponse is /messages/:id/thread/patches/grep.
type PatchGrepResponse struct {
	Data []PatchGrepVersion `json:"data"`
	Meta struct {
		ScannedPatches      int    `json:"scanned_patches"`
		SkippedPatches      int    `json:"skipped_patches"`
		ScannedBytes        int64  `json:"scanned_bytes"`
		OldestScannedSentAt string `json:"oldest_scanned_sent_at"`
		Truncated           bool   `json:"truncated"`
	} `json:"meta"`
}

// MessageBuildsResponse is /messages/:id/builds (no pagination).
type MessageBuildsResponse struct {
	Data []Build `json:"data"`
}

// ThreadPatchRow is one patch attachment in GET /messages/{id}/thread/patches.
type ThreadPatchRow struct {
	AttachmentID int     `json:"attachment_id"`
	Filename     string  `json:"filename"`
	Size         int     `json:"size"`
	MessageID    string  `json:"message_id"`
	SentAt       string  `json:"sent_at"`
	SeriesVer    *int    `json:"series_version"`
	SeriesSeq    *int    `json:"series_seq"`
	Format       string  `json:"format"`
	Subject      *string `json:"subject"`
	FileCount    int     `json:"file_count"`
	Additions    int     `json:"additions"`
	Deletions    int     `json:"deletions"`
}
