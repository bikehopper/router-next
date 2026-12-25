package debug

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"router/pkg/gtfs"
	"router/pkg/raptor"
	"router/pkg/types"
	"router/pkg/utils"
)

func buildTables(gtfsPath string) (*gtfs.GTFSTable, *raptor.RaptorTable) {
	gtfsTable, err := gtfs.ParseGtfs(gtfsPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
		os.Exit(1)
	}

	raptorTable, err := raptor.BuildRaptorTable(gtfsTable, gtfs.TimeToGTFSDate(time.Now()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
		os.Exit(1)
	}

	return gtfsTable, raptorTable
}

func StartServer(port string, gtfsPath string) {
	gtfsTable, raptorTable := buildTables(gtfsPath)

	// Serve Static Files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve route stop ids
	http.HandleFunc("/routes/{routeId}/stops", func(w http.ResponseWriter, r *http.Request) {
		gtfsRouteId := gtfs.GTFSRouteID(r.PathValue("routeId"))
		route, ok := gtfsTable.RoutesById[gtfsRouteId]

		if !ok {
			http.Error(w, "invalid route id", http.StatusBadRequest)
			return
		}

		stopIds := raptorTable.StopsForRoute(route.IndexId)
		stops := utils.Map(stopIds, func(stopId types.StopID) gtfs.GTFSStop { return gtfsTable.Stops[stopId] })
		json.NewEncoder(w).Encode(stops)
	})

	// Serve routes
	http.HandleFunc("/route/{startId}/{endId}", func(w http.ResponseWriter, r *http.Request) {
		gtfsStartId := gtfs.GTFSStopID(r.PathValue("startId"))
		gtfsEndId := gtfs.GTFSStopID(r.PathValue("endId"))

		startStop, ok := gtfsTable.StopsById[gtfsStartId]
		if !ok {
			http.Error(w, "invalid start id", http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(startStop)

		endStop, ok := gtfsTable.StopsById[gtfsEndId]
		if !ok {
			http.Error(w, "invalid end id", http.StatusBadRequest)
			return
		}

		json.NewEncoder(w).Encode(endStop)

		legs := raptorTable.Route(startStop.IndexId, endStop.IndexId, 0)
		json.NewEncoder(w).Encode(legs)

		route := raptorTable.Routes[703]
		json.NewEncoder(w).Encode(route)
	})

	// Serve Index
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "static/index.html")
			return
		}

		fs.ServeHTTP(w, r)
	})

	fmt.Printf("Starting server on port %s \n", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}
