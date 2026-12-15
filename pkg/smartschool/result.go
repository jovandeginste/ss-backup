package smartschool

import (
	"errors"
	"net/url"
	"os"
	"path"

	"github.com/gosimple/slug"
)

var ErrNoNewResults = errors.New("no new results left")

func (ss *SmartSchoolClient) BackupResults() error {
	if !ss.Results {
		return nil
	}

	if err := os.MkdirAll(path.Join(ss.BackupRoot, "results"), 0o750); err != nil {
		return err
	}

	results, err := ss.GetResults()
	if err != nil {
		return err
	}

	for _, r := range results {
		if err := ss.doResultBackup(&r); err != nil {
			return err
		}
	}

	return nil
}

func (ss *SmartSchoolClient) GetResults() ([]SmartSchoolResult, error) {
	query := url.Values{"itemsOnPage": []string{"5000"}}

	return getJSON[[]SmartSchoolResult](ss, "/results/api/v1/evaluations/", query)
}

func (ss *SmartSchoolClient) GetResult(r *SmartSchoolResult) error {
	result, err := getJSON[SmartSchoolResult](ss, "/results/api/v1/evaluations/"+r.Identifier, nil)
	if err != nil {
		return err
	}

	*r = result

	return nil
}

func (ss *SmartSchoolClient) doResultBackup(result *SmartSchoolResult) error {
	r := result.DateRange()
	s := result.Slug()

	ss.logger.Info("Backing up result", "period", r, "result", s)

	resultPath := path.Join(ss.BackupRoot, "results", r, s+".json")
	if fileExists(resultPath) {
		ss.logger.Info("Result already saved", "result", s)

		if ss.StopEarly {
			return ErrNoNewResults
		}

		return nil
	}

	if err := os.MkdirAll(path.Join(ss.BackupRoot, "results", r), 0o750); err != nil {
		return err
	}

	if err := ss.GetResult(result); err != nil {
		return err
	}

	if err := writeJSON(resultPath, result); err != nil {
		return err
	}

	if err := os.Chtimes(resultPath, result.Date, result.Date); err != nil {
		return err
	}

	return nil
}

func (e *SmartSchoolResult) Slug() string {
	d := e.Date.Format("2006-01-02")
	n := slug.Make(e.Name)

	return d + "_" + n
}

func (e *SmartSchoolResult) DateRange() string {
	r := e.Period.SkoreWorkYear.DateRange
	ys := r.Start.Format("2006")
	ye := r.End.Format("2006")

	return ys + "-" + ye
}
