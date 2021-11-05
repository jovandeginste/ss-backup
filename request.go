package main

import (
	"encoding/xml"
	"net/url"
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
	Text interface{} `xml:",cdata"`
	Name string      `xml:"name,attr"`
}

func NewRequestCommandParameters(params map[string]interface{}) RequestCommandParameters {
	var cParams []CommandParameter

	for k, v := range params {
		cParams = append(cParams, NewCommandParameter(k, v))
	}

	return RequestCommandParameters{
		Param: cParams,
	}
}

func NewCommandParameter(name string, value interface{}) CommandParameter {
	return CommandParameter{
		Name: name,
		Text: value,
	}
}

func NewMessageListCommand(box Box) RequestCommand {
	return RequestCommand{
		Subsystem: "postboxes",
		Action:    ActionTypeListMessage,
		Params: NewRequestCommandParameters(map[string]interface{}{
			"boxType":   box,
			"boxID":     0,
			"sortField": "date",
			"sortKey":   "desc",
			"poll":      "false",
			"layout":    "new",
		}),
	}
}

func NewContinueMessagesCommand(box Box) RequestCommand {
	return RequestCommand{
		Subsystem: "postboxes",
		Action:    ActionTypeContinueMessages,
		Params: NewRequestCommandParameters(map[string]interface{}{
			"boxType": box,
			"boxID":   0,
			"layout":  "new",
		}),
	}
}

func NewShowMessageCommand(msgID int, box Box) RequestCommand {
	return RequestCommand{
		Subsystem: "postboxes",
		Action:    ActionTypeShowMessage,
		Params: NewRequestCommandParameters(map[string]interface{}{
			"msgID":     msgID,
			"boxType":   box,
			"limitList": true,
		}),
	}
}

func NewAttachmentListCommand(msgID int, box Box) RequestCommand {
	return RequestCommand{
		Subsystem: "postboxes",
		Action:    ActionTypeListAttachment,
		Params: NewRequestCommandParameters(map[string]interface{}{
			"msgID":     msgID,
			"boxType":   box,
			"limitList": true,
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
