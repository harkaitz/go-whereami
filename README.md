# GO-WHEREAMI

Command-line tool for printing your current latitude and longitude.

Read the command line utility code [cmd/whereami/main.go](cmd/whereami/main.go)
for a library usage example.

## Programs

    Usage: whereami OPTIONS...
    
    Prints the current geographical location.
    
      -l LOCATOR,...  Specify allowed location mechanisms.
      -s SECONDS      Set location cache validity time (default: 60).
      -c              Print "latitude,longitude".
      -e              Include extra information in output.
    
    Location mechanisms: ipinfo

## Go type Monitor

    package whereami // import "."
    
    type Monitor struct {
        Locators []Locator
        Location Location
    }
    
    func NewMonitor(locators []Locator, optJSON string, optEnv bool) (m Monitor, err error)
    func (m *Monitor) ClearLocation()
    func (m *Monitor) GetCoordinates(timeResolutionSec int) (coor string, extra string, err error)
    func (m *Monitor) GetLocationFile() (filename string, err error)
    func (m *Monitor) LoadLocation(filename string) (err error)
    func (m *Monitor) SaveLocation(filename string) (err error)

## TODO

1. Add support for geoclue, gpsd, google, opencage, mapbox, here, tomtom.
2. Add "-z" for timezone, "-a" for address etc.

## Collaborating

Feel free to open bug reports and feature/pull requests.

More software like this here:

1. [https://harkadev.com/prj/](https://harkadev.com/prj/)
2. [https://devreal.org](https://devreal.org)
