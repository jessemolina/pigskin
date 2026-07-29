package fantasypros

import (
	"testing"

	"github.com/mentaurolabs/go-check"

	"github.com/jessemolina/pigskin/internal/domain/player"
	"github.com/jessemolina/pigskin/internal/domain/playerweekview"
	wire "github.com/jessemolina/pigskin/pkg/fantasypros"
)

func TestTranslatePosition(t *testing.T) {
	table := check.NewTable[string, player.Position](
		check.WithPureFunc[string, player.Position](translatePosition),
	)
	table.Add(
		check.NewCase("QB", "QB", player.PositionQB),
		check.NewCase("RB", "RB", player.PositionRB),
		check.NewCase("WR", "WR", player.PositionWR),
		check.NewCase("TE", "TE", player.PositionTE),
		check.NewCase("K", "K", player.PositionK),
		check.NewCase("DST", "DST", player.PositionDEF),
		check.NewCase("DEF alias", "DEF", player.PositionDEF),
		check.NewCase("unrecognized empty", "", player.Position("")),
		check.NewCase("unrecognized garbage", "IDP", player.Position("")),
	)
	table.Run(t)
}

func TestTranslateScoringFormat(t *testing.T) {
	table := check.NewTable[wire.ScoringFormat, playerweekview.ScoringFormat](
		check.WithPureFunc[wire.ScoringFormat, playerweekview.ScoringFormat](translateScoringFormat),
	)
	table.Add(
		check.NewCase("PPR", wire.ScoringPPR, playerweekview.ScoringPPR),
		check.NewCase("HALF", wire.ScoringHalfPPR, playerweekview.ScoringHalfPPR),
		check.NewCase("STD", wire.ScoringStandard, playerweekview.ScoringStandard),
		check.NewCase("unknown", wire.ScoringFormat("SUPERFLEX"), playerweekview.ScoringFormat("")),
	)
	table.Run(t)
}

// pointsForFormatInput carries pointsForFormat's two args as a single
// value so it fits go-check's homogeneous-input shape.
type pointsForFormatInput struct {
	stats  wire.ProjectionsStats
	format playerweekview.ScoringFormat
}

func TestPointsForFormat(t *testing.T) {
	stats := wire.ProjectionsStats{
		Points:     240.5,
		PointsPPR:  310.0,
		PointsHalf: 275.25,
	}

	fn := func(in pointsForFormatInput) float64 { return pointsForFormat(in.stats, in.format) }
	table := check.NewTable[pointsForFormatInput, float64](
		check.WithPureFunc[pointsForFormatInput, float64](fn),
		check.WithEvaluator[pointsForFormatInput, float64](check.ApproximateEpsilon(0.0001)),
	)
	table.Add(
		check.NewCase("PPR picks points_ppr", pointsForFormatInput{stats, playerweekview.ScoringPPR}, 310.0),
		check.NewCase("Half picks points_half", pointsForFormatInput{stats, playerweekview.ScoringHalfPPR}, 275.25),
		check.NewCase("Standard picks points", pointsForFormatInput{stats, playerweekview.ScoringStandard}, 240.5),
		check.NewCase("empty format falls back to standard points",
			pointsForFormatInput{stats, playerweekview.ScoringFormat("")}, 240.5),
	)
	table.Run(t)
}
