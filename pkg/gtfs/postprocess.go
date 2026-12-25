package gtfs

import "router/pkg/types"

func routesById(routes []GTFSRoute) map[GTFSRouteID]GTFSRouteEntry {
	gtfsRouteMap := make(map[GTFSRouteID]GTFSRouteEntry, len(routes))
	for i := range routes {
		gtfsRouteMap[routes[i].GtfsId] = GTFSRouteEntry{IndexId: types.RouteID(i), Route: &routes[i]}
	}

	return gtfsRouteMap
}

func stopsById(stops []GTFSStop) map[GTFSStopID]GTFSStopEntry {
	gtfsStopMap := make(map[GTFSStopID]GTFSStopEntry, len(stops))
	for i := range stops {
		gtfsStopMap[stops[i].GtfsId] = GTFSStopEntry{IndexId: types.StopID(i), Stop: &stops[i]}
	}

	return gtfsStopMap
}

func servicesById(services []GTFSService) map[GTFSServiceID]*GTFSService {
	gtfsServiceMap := make(map[GTFSServiceID]*GTFSService, len(services))
	for i := range services {
		gtfsServiceMap[services[i].GtfsId] = &services[i]
	}

	return gtfsServiceMap
}

func serviceExceptionsByDateById(
	serviceExceptions []GTFSServiceException,
) map[GTFSServiceID]map[GTFSDate]GTFSServiceExceptionType {
	gtfsServiceExceptionMap := make(map[GTFSServiceID]map[GTFSDate]GTFSServiceExceptionType, len(serviceExceptions))
	for _, serviceException := range serviceExceptions {
		_, ok := gtfsServiceExceptionMap[serviceException.GtfsServiceId]
		if !ok {
			gtfsServiceExceptionMap[serviceException.GtfsServiceId] = make(map[GTFSDate]GTFSServiceExceptionType)
		}

		gtfsServiceExceptionMap[serviceException.GtfsServiceId][serviceException.Date] = serviceException.ExceptionType
	}

	return gtfsServiceExceptionMap
}
