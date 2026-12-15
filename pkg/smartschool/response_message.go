package smartschool

import (
	"strings"
	"time"

	"github.com/go-gomail/gomail"
)

type ServerResponseMessage struct {
	ID                       int                           `xml:"id"`
	From                     string                        `xml:"from"`
	FromImage                string                        `xml:"fromImage"`
	Subject                  string                        `xml:"subject"`
	Date                     string                        `xml:"date"`
	Body                     string                        `xml:"body"`
	Status                   int                           `xml:"status"`
	Attachment               int                           `xml:"attachment"`
	Unread                   int                           `xml:"unread"`
	Label                    int                           `xml:"label"`
	Deleted                  int                           `xml:"deleted"`
	AllowReply               int                           `xml:"allowreply"`
	AllowReplyEnabled        int                           `xml:"allowreplyenabled"`
	HasReply                 int                           `xml:"hasreply"`
	HasForward               int                           `xml:"hasForward"`
	RealBox                  string                        `xml:"realBox"`
	Receivers                ServerResponseMessageReceiver `xml:"receivers"`
	CcReceivers              ServerResponseMessageReceiver `xml:"ccreceivers"`
	BccReceivers             ServerResponseMessageReceiver `xml:"bccreceivers"`
	SenderPicture            string                        `xml:"senderPicture"`
	MarkedInLVS              string                        `xml:"markedInLVS"`
	FromTeam                 string                        `xml:"fromTeam"`
	TotalNrOtherToReciviers  string                        `xml:"totalNrOtherToReciviers"`
	TotalNrOtherCcReceivers  string                        `xml:"totalnrOtherCcReceivers"`
	TotalNrOtherBccReceivers string                        `xml:"totalnrOtherBccReceivers"`
}

type ServerResponseMessageReceiver struct {
	To []string `xml:"to"`
}

func MessageSmartSchoolModule() SmartSchoolModule {
	return SmartSchoolModule{
		"module": []string{"Messages"},
		"file":   []string{"dispatcher"},
	}
}

func (m *ServerResponseMessage) HasAttachments() bool {
	return m.Attachment > 0
}

func (m *ServerResponseMessage) AllTo() string {
	return strings.Join(m.Receivers.ToList(), ", ")
}

func (m *ServerResponseMessage) AllCc() string {
	return strings.Join(m.CcReceivers.ToList(), ", ")
}

func (m *ServerResponseMessage) AllBcc() string {
	return strings.Join(m.BccReceivers.ToList(), ", ")
}

func (m *ServerResponseMessage) ParsedDate() (time.Time, error) {
	return time.Parse("2006-01-02 15:04", m.Date)
}

func (r *ServerResponseMessageReceiver) ToList() []string {
	var list []string

	list = append(list, r.To...)

	return list
}

func (m *ServerResponseMessage) ToEml() *gomail.Message {
	result := gomail.NewMessage()

	result.SetHeader("From", m.From)

	if d, err := m.ParsedDate(); err != nil {
		result.SetDateHeader("Date", d)
	}

	if len(m.Receivers.To) > 0 {
		result.SetHeader("To", m.AllTo())
	}

	if len(m.CcReceivers.To) > 0 {
		result.SetHeader("Cc", m.AllCc())
	}

	if len(m.BccReceivers.To) > 0 {
		result.SetHeader("Bcc", m.AllBcc())
	}

	result.SetHeader("Subject", m.Subject)
	result.SetBody("text/html", m.Body)

	return result
}
