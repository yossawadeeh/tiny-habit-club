package requestForm

// ClubStreamRequest opens a club's stream. Last-Event-ID (header, or the
// lastEventId query for clients that can't set headers) resumes after the
// last event the client got (RT-S3).
type ClubStreamRequest struct {
	ClubID           string `path:"clubId" required:"true"`
	LastEventID      string `header:"Last-Event-ID" description:"id of the last event received" example:"42"`
	LastEventIDQuery string `query:"lastEventId" description:"Same as the Last-Event-ID header" example:"42"`
}
