package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"
)

const cbrEndpoint = "https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx"

// CBRService fetches the Central Bank of Russia key rate over SOAP.
type CBRService struct {
	margin      float64
	defaultRate float64
	client      *http.Client
	log         *logrus.Logger
}

// NewCBRService constructs a CBRService.
func NewCBRService(margin, defaultRate float64, log *logrus.Logger) *CBRService {
	return &CBRService{
		margin:      margin,
		defaultRate: defaultRate,
		client:      &http.Client{Timeout: 10 * time.Second},
		log:         log,
	}
}

// GetKeyRate returns the current key rate plus the bank margin. If the CBR
// service is unreachable it falls back to the configured default rate.
func (s *CBRService) GetKeyRate() float64 {
	rate, err := s.fetchRate()
	if err != nil {
		s.log.WithError(err).Warn("CBR key rate unavailable, using default rate")
		return s.defaultRate + s.margin
	}
	return rate + s.margin
}

func (s *CBRService) fetchRate() (float64, error) {
	raw, err := s.sendRequest(buildSOAPRequest())
	if err != nil {
		return 0, err
	}
	return parseXMLResponse(raw)
}

func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
        <soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
            <soap12:Body>
                <KeyRate xmlns="http://web.cbr.ru/">
                    <fromDate>%s</fromDate>
                    <ToDate>%s</ToDate>
                </KeyRate>
            </soap12:Body>
        </soap12:Envelope>`, fromDate, toDate)
}

func (s *CBRService) sendRequest(soapRequest string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, cbrEndpoint, bytes.NewBufferString(soapRequest))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response error: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d from CBR", resp.StatusCode)
	}
	return rawBody, nil
}

func parseXMLResponse(rawBody []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(rawBody); err != nil {
		return 0, fmt.Errorf("parse XML error: %w", err)
	}

	krElements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(krElements) == 0 {
		return 0, errors.New("no key rate data found")
	}

	// The CBR returns rows ordered by date; take the most recent (last) entry.
	latest := krElements[len(krElements)-1]
	rateElement := latest.FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("Rate element missing")
	}

	var rate float64
	if _, err := fmt.Sscanf(rateElement.Text(), "%f", &rate); err != nil {
		return 0, fmt.Errorf("rate conversion error: %w", err)
	}
	return rate, nil
}
