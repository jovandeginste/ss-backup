package smartschool

import (
	"encoding/xml"
	"net/url"
)

const (
	SubsystemPostboxes = "postboxes"

	RequestCommandParameterBoxType   = "boxType"
	RequestCommandParameterBoxID     = "boxID"
	RequestCommandParameterSortField = "sortField"
	RequestCommandParameterSortKey   = "sortKey"
	RequestCommandParameterPoll      = "poll"
	RequestCommandParameterLayout    = "layout"
)

type Request struct {
	XMLName xml.Name         `xml:"request"`
	Command []RequestCommand `xml:"command"`
}

type RequestCommand struct {
	Subsystem string                   `xml:"subsystem"`
	Action    ServerResponseActionType `xml:"action"`
	Params    RequestCommandParameters `xml:"params"`
}

type RequestCommandParameters struct {
	Param []CommandParameter `xml:"param"`
}

type CommandParameter struct {
	Text any    `xml:",cdata"`
	Name string `xml:"name,attr"`
}

func NewRequestCommandParameters(params map[string]any) RequestCommandParameters {
	var cParams []CommandParameter

	for k, v := range params {
		cParams = append(cParams, NewCommandParameter(k, v))
	}

	return RequestCommandParameters{
		Param: cParams,
	}
}

func NewCommandParameter(name string, value any) CommandParameter {
	return CommandParameter{
		Name: name,
		Text: value,
	}
}

func NewMessageListCommand(box Box) RequestCommand {
	return RequestCommand{
		Subsystem: SubsystemPostboxes,
		Action:    ActionTypeListMessage,
		Params: NewRequestCommandParameters(map[string]any{
			RequestCommandParameterBoxType:   box,
			RequestCommandParameterBoxID:     0,
			RequestCommandParameterSortField: "date",
			RequestCommandParameterSortKey:   "desc",
			RequestCommandParameterPoll:      "false",
			RequestCommandParameterLayout:    "new",
		}),
	}
}

func NewContinueMessagesCommand(box Box) RequestCommand {
	return RequestCommand{
		Subsystem: SubsystemPostboxes,
		Action:    ActionTypeContinueMessages,
		Params: NewRequestCommandParameters(map[string]any{
			RequestCommandParameterBoxType: box,
			RequestCommandParameterBoxID:   0,
			RequestCommandParameterLayout:  "new",
		}),
	}
}

func NewShowMessageCommand(msgID int, box Box) RequestCommand {
	return RequestCommand{
		Subsystem: SubsystemPostboxes,
		Action:    ActionTypeShowMessage,
		Params: NewRequestCommandParameters(map[string]any{
			"msgID":                        msgID,
			RequestCommandParameterBoxType: box,
			"limitList":                    true,
		}),
	}
}

func NewAttachmentListCommand(msgID int, box Box) RequestCommand {
	return RequestCommand{
		Subsystem: SubsystemPostboxes,
		Action:    ActionTypeListAttachment,
		Params: NewRequestCommandParameters(map[string]any{
			"msgID":                        msgID,
			RequestCommandParameterBoxType: box,
			"limitList":                    true,
		}),
	}
}

func (r *Request) EncodeCommand() (string, error) {
	data, err := xml.Marshal(r)
	if err != nil {
		return "", err
	}

	postBody := url.Values{
		"command": {string(data)},
	}

	return postBody.Encode(), nil
}
