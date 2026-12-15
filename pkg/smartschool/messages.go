package smartschool

import (
	"errors"
	"os"
	"path"
	"strconv"
)

var ErrNoNewMessages = errors.New("no new messages left")

func (ss *SmartSchoolClient) BackupMessages() error {
	if !ss.Messages {
		return nil
	}

	for _, box := range AllBoxes() {
		if err := ss.SaveBox(box); err != nil {
			return err
		}
	}

	return nil
}

func (ss *SmartSchoolClient) GetMessage(msgID int, box Box) (*ServerResponse, error) {
	ss.logger.Info("Fetching message", "id", msgID, "box", box)

	request := &Request{
		Command: []RequestCommand{
			NewShowMessageCommand(msgID, box),
			NewAttachmentListCommand(msgID, box),
		},
	}

	return ss.DoPost(MessageSmartSchoolModule(), request)
}

func (ss *SmartSchoolClient) SaveMessage(msgID int, box Box) error {
	msgIDstr := strconv.Itoa(msgID)
	msgPath := path.Join(ss.BackupRoot, string(box), msgIDstr)
	filename := path.Join(msgPath, msgIDstr+".json")

	ss.logger.Debug("Writing message", "id", msgID, "box", box, "file", filename)

	if fileExists(filename) {
		ss.logger.Info("Message already saved", "id", msgID, "box", box)

		if ss.StopEarly {
			return ErrNoNewMessages
		}

		return nil
	}

	msg, err := ss.GetMessage(msgID, box)
	if err != nil {
		return err
	}

	j, err := msg.ToJSON()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(msgPath, 0o750); err != nil {
		return err
	}

	if err := ss.saveAttachments(msg, msgID, box, msgPath); err != nil {
		return err
	}

	return os.WriteFile(filename, j, 0o644) //nolint:gosec
}

func (ss *SmartSchoolClient) saveAttachments(msg *ServerResponse, msgID int, box Box, msgPath string) error {
	for _, a := range msg.Response.Actions.Action {
		if a.Data.Attachmentlist == nil {
			continue
		}

		for _, att := range a.Data.Attachmentlist.Attachment {
			if err := ss.saveAttachment(att, msgID, box, msgPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func (ss *SmartSchoolClient) saveAttachment(att ServerResponseAttachmentListAttachment, msgID int, box Box, msgPath string) error {
	attFilename := path.Join(msgPath, att.Name)

	ss.logger.Debug("Downloading attachment", "attachmentID", att.FileID, "messageID", msgID, "box", box, "file", attFilename, "size", att.Size)

	res, err := ss.Fetch(att)
	if err != nil {
		return err
	}

	return os.WriteFile(attFilename, res, 0o644) //nolint:gosec
}

func (ss *SmartSchoolClient) SaveBox(box Box) error {
	ss.logger.Info("Fetching messages", "box", box)

	return ss.doSaveBox(NewMessageListCommand(box), box)
}

func (ss *SmartSchoolClient) doSaveBox(cmd RequestCommand, box Box) error {
	ss.logger.Debug("Fetching messages (continued)", "box", box)

	request := &Request{
		Command: []RequestCommand{
			cmd,
		},
	}

	sr, err := ss.DoPost(MessageSmartSchoolModule(), request)
	if err != nil {
		return err
	}

	return ss.parseBoxActions(box, sr.Response.Actions.Action)
}

func (ss *SmartSchoolClient) parseBoxActions(box Box, actions []ServerResponseAction) error {
	for _, a := range actions {
		if len(actions) == 1 && a.Command == "rebuildfinish" {
			return nil
		}

		if a.Data.Messages == nil {
			continue
		}

		ss.logger.Debug("Parsing messages", "count", len(a.Data.Messages.Message))

		for _, m := range a.Data.Messages.Message {
			if err := ss.SaveMessage(m.ID, box); err != nil {
				if errors.Is(err, ErrNoNewMessages) {
					ss.logger.Warn("All messages downloaded", "box", box)

					return nil
				}

				return err
			}
		}
	}

	return ss.doSaveBox(NewContinueMessagesCommand(box), box)
}
