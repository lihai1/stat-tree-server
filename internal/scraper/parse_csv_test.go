package scraper

import (
	"strings"
	"testing"
)

func TestParseCSV_ShortRowIsSkipped(t *testing.T) {
	t.Parallel()
	// The middle row has no strong number: 8 fields instead of 9.
	csv := "draw,date,1,2,3,4,5,6,strong\n" +
		"3801,22/12/2026,8,9,10,11,12,13,6\n" +
		"3800,19/12/2026,1,2,3,4,5,6\n" +
		"3799,15/12/2026,1,2,3,4,5,6,7\n"

	got, err := NewPaisScraper().parseCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatalf("one short row must not fail the file: %v", err)
	}
	if len(got) != 2 || got[0].DrawNumber != 3801 || got[1].DrawNumber != 3799 {
		t.Fatalf("expected draws 3801 and 3799, got %+v", got)
	}
}

func TestParseCSV_DrawsBeforeTheArchiveAreSkipped(t *testing.T) {
	t.Parallel()
	csv := "draw,date,1,2,3,4,5,6,strong\n" +
		"9410,08/03/1994,18,19,25,28,40,42,21\n" +
		"9409,07/03/1994,1,2,3,4,5,6,7\n" +
		"1,01/06/1968,1,2,3,4,5,49,8\n"

	got, err := NewPaisScraper().parseCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DrawNumber != 9410 {
		t.Fatalf("expected only draw 9410, the first of the archive, got %+v", got)
	}
}
