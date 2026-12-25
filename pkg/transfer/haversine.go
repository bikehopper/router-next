package transfer

import (
	"fmt"
	"math"
	"sort"
	"time"

	"gonum.org/v1/gonum/spatial/kdtree"

	"router/pkg/gtfs"
	"router/pkg/types"
)

const (
	TransferRadiusMeters     = 500.0
	metersPerDegreeLatitude  = 111_132.0
	earthRadius              = 6_371_000
	bikeSpeedMetersPerSecond = 5
)

func CalculateTransfers(
	gtfsTransfers []gtfs.GTFSTransfer,
	gtfsStops []gtfs.GTFSStop,
	gtfsStopIdMap map[gtfs.GTFSStopID]types.StopID,
) *TransferTable {
	start := time.Now()

	numStops := len(gtfsStops)
	offsets := make([]uint32, numStops+1)

	var transferTargets = make([]types.StopID, 0)

	var transferWeights = make([]types.DualWeight, 0)

	wrappedStops := make(ComparableStops, len(gtfsStops))
	for i, stop := range gtfsStops {
		wrappedStops[i] = ComparableStop{GTFSStop: stop}
	}

	tree := kdtree.New(wrappedStops, false)
	maxDistSq := TransferRadiusMeters * TransferRadiusMeters
	keep := kdtree.NewDistKeeper(maxDistSq)

	for stopIdx, stop := range gtfsStops {
		keep.Heap = keep.Heap[:1]
		keep.Heap[0] = kdtree.ComparableDist{Dist: maxDistSq}

		tree.NearestSet(keep, ComparableStop{stop})

		numNeighbors := len(keep.Heap)
		offsets[stopIdx+1] = offsets[stopIdx] + uint32(numNeighbors)

		for _, neighborDist := range keep.Heap[1:] {
			neighbor := neighborDist.Comparable.(ComparableStop).GTFSStop
			transferTargets = append(transferTargets, gtfsStopIdMap[neighbor.GtfsId])
			dist := math.Sqrt(neighborDist.Dist)
			time := uint32(math.Round(dist / bikeSpeedMetersPerSecond))
			weight := types.DualWeight{RealTime: time, PenalizedCost: time}
			transferWeights = append(transferWeights, weight)
		}
	}

	fmt.Printf("Found %d Haversine transfers. %s\n", len(transferWeights), time.Since(start))

	return &TransferTable{
		OffsetOfStop:    offsets,
		TransferTarget:  transferTargets,
		TransferWeights: transferWeights,
	}
}

type ComparableStop struct {
	gtfs.GTFSStop
}

func (s ComparableStop) Compare(b kdtree.Comparable, d kdtree.Dim) float64 {
	t := b.(ComparableStop)

	switch d {
	case 0:
		return (s.Lat - t.Lat) * metersPerDegreeLatitude
	case 1:
		return (s.Lon - t.Lon) * metersPerDegreeLatitude * math.Cos(degreesToRadians((s.Lat+t.Lat)/2))
	}

	panic(fmt.Sprintf("invalid dimension: %d", d))
}

func (s ComparableStop) Dims() int { return 2 }

func (s ComparableStop) Distance(b kdtree.Comparable) float64 {
	t := b.(ComparableStop)
	hDist := haversineMeters(s.Lat, s.Lon, t.Lat, t.Lon)

	return hDist * hDist
}

type ComparableStops []ComparableStop

func (ss ComparableStops) Index(i int) kdtree.Comparable         { return ss[i] }
func (ss ComparableStops) Len() int                              { return len(ss) }
func (ss ComparableStops) Slice(start, end int) kdtree.Interface { return ss[start:end] }
func (ss ComparableStops) Pivot(d kdtree.Dim) int {
	sort.Slice(ss, func(i, j int) bool {
		if d == 0 {
			return ss[i].Lat < ss[j].Lat
		}

		return ss[i].Lon < ss[j].Lon
	})

	return len(ss) / 2
}

func degreesToRadians(d float64) float64 {
	return d * math.Pi / 180
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	lat1R := degreesToRadians(lat1)
	lat2R := degreesToRadians(lat2)
	dLat := lat2R - lat1R
	dLon := degreesToRadians(lon2 - lon1)

	havLat := math.Pow(math.Sin(dLat/2), 2)
	havLon := math.Pow(math.Sin(dLon/2), 2)

	havTheta := havLat + math.Cos((lat1R))*math.Cos(lat2R)*havLon
	theta := 2 * math.Atan2(math.Sqrt(havTheta), math.Sqrt(1-havTheta))

	return earthRadius * theta
}
