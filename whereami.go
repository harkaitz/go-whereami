package whereami

import (
	"fmt"
	"time"
	"encoding/json"
	"os"
)

type Locator interface {
	ConfigEnv() (err error)
	ConfigJSON(json string) (err error)
	Sync() (err error)
}

type LocatorCoordinates interface {
	Locator
	GetCoordinates() (coor string, extra string, err error)
}

type Location struct {
	Coordinates     string
	CoordinatesDate time.Time
}

type Monitor struct {
	Locators []Locator
	Location   Location
}

func NewMonitor(locators []Locator, optJSON string, optEnv bool) (m Monitor, err error) {
	var loc Locator
	m.Locators = locators
	for _, loc = range(m.Locators) {
		if optJSON != "" {
			err = loc.ConfigJSON(optJSON)
			if err != nil { return }
		}
		if optEnv {
			err = loc.ConfigEnv()
			if err != nil { return }
		}
	}
	return
}

func (m *Monitor) SaveLocation(filename string) (err error) {
	var data []byte
	var file *os.File
	
	data, err = json.MarshalIndent(m.Location, "", "  ")
	if err != nil { return }

	file, err = os.Create(filename)
	if err != nil { return }
	defer file.Close()

	_, err = file.Write(data)
	file.Write([]byte("\n"))
	return
}

func (m *Monitor) LoadLocation(filename string) (err error) {
	var file *os.File
	file, err = os.Open(filename)
	if err != nil && os.IsNotExist(err) { return nil }
	if err != nil { return }
	defer file.Close()
	err = json.NewDecoder(file).Decode(&m.Location)
	return
}

func (m *Monitor) ClearLocation() {
	m.Location.Coordinates = ""
	m.Location.CoordinatesDate = time.Time{}
}

func (m *Monitor) GetLocationFile() (filename string, err error) {
	var homeDir string
	homeDir, err = os.UserHomeDir()
	if err != nil { return }
	filename = fmt.Sprintf("%s/.whereami.cache.json", homeDir)
	return
}


// -------------------------------------------------------------------

func (m *Monitor) GetCoordinates(timeResolutionSec int) (coor string, extra string, err error) {
	var loc      Locator
	var locCoor  LocatorCoordinates
	var locCoorB bool
	var now      time.Time = time.Now()

	if m.Location.Coordinates != "" {
		deltaSec := now.Sub(m.Location.CoordinatesDate).Seconds()
		if int(deltaSec) <= timeResolutionSec {
			coor = m.Location.Coordinates
			return
		}
	}

	for _, loc = range(m.Locators) {
		err = loc.Sync()
		if err != nil { return }
		locCoor, locCoorB = loc.(LocatorCoordinates)
		if !locCoorB { continue }
		coor, extra, err = locCoor.GetCoordinates()
		if err != nil { return }
		m.Location.Coordinates = coor
		m.Location.CoordinatesDate = now
		return
	}

	err = fmt.Errorf("no method for coordinates")
	return
}

