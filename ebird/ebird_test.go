package ebird

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDownloadMLAsset_Sound(t *testing.T) {
	const assetID = "12345"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/asset/" + assetID + "/2400":
			// Photo not found; this is a sound asset.
			http.NotFound(w, r)
		case "/asset/" + assetID + "/mp3":
			// audio/mpeg3 is what the Macaulay Library CDN actually sends,
			// verified against it. The previous fixture said audio/mpeg, a
			// plausible invention, and that is why nobody noticed that no
			// sound file could be downloaded at all.
			w.Header().Set("Content-Type", "audio/mpeg3")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("fake mp3 data"))
		default:
			t.Errorf("Unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	filename, isPhoto, err := downloadMLAsset(server.URL, assetID)
	if err != nil {
		t.Fatalf("downloadMLAsset() error = %v", err)
	}
	defer os.Remove(filename)

	if isPhoto {
		t.Errorf("Expected isPhoto=false for a sound asset, got true")
	}
	// The extension must be exactly .mp3, not merely one of the several the
	// system mime database associates with audio/mpeg. Accepting any of them
	// is what let the filename vary by machine (product.mediaFilename).
	if ext := filepath.Ext(filename); ext != ".mp3" {
		t.Errorf("Sound extension = %q, want %q (product.mediaFilename)", ext, ".mp3")
	}
}

func TestDownloadMLAsset_Photo(t *testing.T) {
	const assetID = "67890"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/asset/" + assetID + "/2400":
			w.Header().Set("Content-Type", "image/jpeg")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("fake jpeg data"))
		default:
			t.Errorf("Unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	filename, isPhoto, err := downloadMLAsset(server.URL, assetID)
	if err != nil {
		t.Fatalf("downloadMLAsset() error = %v", err)
	}
	defer os.Remove(filename)

	if !isPhoto {
		t.Errorf("Expected isPhoto=true for a photo asset, got false")
	}
	if ext := filepath.Ext(filename); ext != ".jpg" {
		t.Errorf("Photo extension = %q, want %q (product.mediaFilename)", ext, ".jpg")
	}
}

func TestRecord_Observed(t *testing.T) {
	testCases := []struct {
		name     string
		record   Record
		expected time.Time
		hasError bool
	}{
		{
			name: "Date only with dash",
			record: Record{
				Date: "2023-01-02",
			},
			expected: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name: "Date only with slash",
			record: Record{
				Date: "1/2/2023",
			},
			expected: time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name: "Date and time with dash",
			record: Record{
				Date: "2023-01-02",
				Time: "03:04 PM",
			},
			expected: time.Date(2023, 1, 2, 15, 4, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name: "Date and time with slash",
			record: Record{
				Date: "1/2/2023",
				Time: "3:04 PM",
			},
			expected: time.Date(2023, 1, 2, 15, 4, 0, 0, time.UTC),
			hasError: false,
		},
		{
			name: "Invalid date",
			record: Record{
				Date: "invalid-date",
			},
			hasError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			observed, err := tc.record.Observed()
			if tc.hasError {
				if err == nil {
					t.Errorf("Expected an error, but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if !observed.Equal(tc.expected) {
					t.Errorf("Expected %v, but got %v", tc.expected, observed)
				}
			}
		})
	}
}

func TestRecords(t *testing.T) {
	csvData := `Submission ID,Common Name,Scientific Name,Taxonomic Order,Count,State/Province,County,Location ID,Location,Latitude,Longitude,Date,Time,Protocol,Duration (Min),All Obs Reported,Distance Traveled (km),Area Covered (ha),Number of Observers,Breeding Code,Observation Details,Checklist Comments,ML Catalog Numbers
S123,American Robin,Turdus migratorius,1,1,CA,Santa Clara,L123,Some Park,37.123,-122.123,2023-01-02,03:04 PM,Stationary,60,1,0,0,1,,,
`
	tmpfile, err := os.CreateTemp("", "test.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(csvData)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	records, err := Records(tmpfile.Name())
	if err != nil {
		t.Fatalf("Records() error: %v", err)
	}

	var recs []Record
	for rec := range records {
		recs = append(recs, rec)
	}

	if len(recs) != 1 {
		t.Fatalf("Expected 1 record, but got %d", len(recs))
	}

	expectedRecord := Record{
		Line:           2,
		SubmissionID:   "S123",
		CommonName:     "American Robin",
		ScientificName: "Turdus migratorius",
		Count:          "1",
		StateProvince:  "CA",
		County:         "Santa Clara",
		LocationID:     "L123",
		Location:       "Some Park",
		Latitude:       "37.123",
		Longitude:      "-122.123",
		Date:           "2023-01-02",
		Time:           "03:04 PM",
		Protocol:       "Stationary",
	}

	rec := recs[0]
	if rec.Line != expectedRecord.Line ||
		rec.SubmissionID != expectedRecord.SubmissionID ||
		rec.CommonName != expectedRecord.CommonName ||
		rec.ScientificName != expectedRecord.ScientificName ||
		rec.Count != expectedRecord.Count ||
		rec.StateProvince != expectedRecord.StateProvince ||
		rec.County != expectedRecord.County ||
		rec.LocationID != expectedRecord.LocationID ||
		rec.Location != expectedRecord.Location ||
		rec.Latitude != expectedRecord.Latitude ||
		rec.Longitude != expectedRecord.Longitude ||
		rec.Date != expectedRecord.Date ||
		rec.Time != expectedRecord.Time ||
		rec.Protocol != expectedRecord.Protocol {
		t.Errorf("Expected record %+v, but got %+v", expectedRecord, rec)
	}
}

func TestObservationID_Valid(t *testing.T) {
	testCases := []struct {
		name string
		id   ObservationID
		want bool
	}{
		{
			name: "valid",
			id:   ObservationID{SubmissionID: "S123", ScientificName: "Turdus migratorius"},
			want: true,
		},
		{
			name: "missing submission id",
			id:   ObservationID{ScientificName: "Turdus migratorius"},
			want: false,
		},
		{
			name: "missing scientific name",
			id:   ObservationID{SubmissionID: "S123"},
			want: false,
		},
		{
			name: "both missing",
			id:   ObservationID{},
			want: false,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.id.Valid(); got != tc.want {
				t.Errorf("ObservationID.Valid() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestFileExtension covers the mapping directly, including the cases the two
// download tests can't reach. The extension has to be the same on every
// machine, and the function must never fail: refusing to download a user's
// sound file because its content type wasn't recognized is a far worse outcome
// than naming it slightly wrong (tech.platformIndependent, product.mediaFilename).
func TestFileExtension(t *testing.T) {
	tests := []struct {
		contentType  string
		isPhoto      bool
		want         string
		wantFallback bool // reached the endpoint default rather than the map
	}{
		// Content types confirmed against the Macaulay Library CDN.
		{contentType: "image/jpeg", isPhoto: true, want: ".jpg"},
		{contentType: "audio/mpeg3", want: ".mp3"},
		// Registered spelling, in case the CDN ever switches to it.
		{contentType: "audio/mpeg", want: ".mp3"},
		{contentType: "image/png", isPhoto: true, want: ".png"},
		// Parameters are legal on the header and must not defeat the lookup.
		{contentType: "image/jpeg; charset=binary", isPhoto: true, want: ".jpg"},
		{contentType: "IMAGE/JPEG", isPhoto: true, want: ".jpg"},
		// Unrecognized: fall back to what the endpoint implies rather than
		// failing, which is what lost every sound file.
		{contentType: "audio/x-something-new", want: ".mp3", wantFallback: true},
		{contentType: "image/webp", isPhoto: true, want: ".jpg", wantFallback: true},
		{contentType: "", want: ".mp3", wantFallback: true},
		{contentType: "not a media type", isPhoto: true, want: ".jpg", wantFallback: true},
	}
	for _, tt := range tests {
		name := tt.contentType
		if name == "" {
			name = "empty"
		}
		t.Run(name, func(t *testing.T) {
			// The fallback returns the same answer as the map for the types
			// birdsync sees, so comparing extensions alone can't tell whether
			// a type is actually mapped. Watch for the warning instead:
			// without this, deleting audio/mpeg3 from the map changes nothing
			// that any test can see.
			var logged bytes.Buffer
			log.SetOutput(&logged)
			defer log.SetOutput(os.Stderr)

			got := fileExtension(tt.contentType, tt.isPhoto)
			if got != tt.want {
				t.Errorf("fileExtension(%q, isPhoto=%v) = %q, want %q",
					tt.contentType, tt.isPhoto, got, tt.want)
			}
			fellBack := strings.Contains(logged.String(), "Unrecognized Content-Type")
			if fellBack != tt.wantFallback {
				t.Errorf("fileExtension(%q) fell back to the endpoint default = %v, want %v: %s",
					tt.contentType, fellBack, tt.wantFallback, logged.String())
			}
		})
	}
}

func writeTestZip(t *testing.T, zipPath string, entries map[string]string) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRecordsFromZip(t *testing.T) {
	const csvData = `Submission ID,Common Name,Scientific Name,Taxonomic Order,Count,State/Province,County,Location ID,Location,Latitude,Longitude,Date,Time,Protocol,Duration (Min),All Obs Reported,Distance Traveled (km),Area Covered (ha),Number of Observers,Breeding Code,Observation Details,Checklist Comments,ML Catalog Numbers
S123,American Robin,Turdus migratorius,1,1,CA,Santa Clara,L123,Some Park,37.123,-122.123,2023-01-02,03:04 PM,Stationary,60,1,0,0,1,,,
`
	t.Run("MyEBirdData.csv at archive root", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "ebird_export.zip")
		writeTestZip(t, zipPath, map[string]string{
			"MyEBirdData.csv": csvData,
		})

		records, err := Records(zipPath)
		if err != nil {
			t.Fatalf("Records(%s) error = %v", zipPath, err)
		}
		var recs []Record
		for rec := range records {
			recs = append(recs, rec)
		}
		if len(recs) != 1 {
			t.Fatalf("got %d records, want 1", len(recs))
		}
		if recs[0].SubmissionID != "S123" || recs[0].ScientificName != "Turdus migratorius" || recs[0].Line != 2 {
			t.Errorf("got record %+v, want S123 / Turdus migratorius at line 2", recs[0])
		}
	})

	t.Run("MyEBirdData.csv inside folder with __MACOSX metadata ignored", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "EBIRD_EXPORT.ZIP")
		writeTestZip(t, zipPath, map[string]string{
			"__MACOSX/ebird_123/._MyEBirdData.csv": "macOS AppleDouble garbage",
			"ebird_123/myebirddata.csv":            csvData,
		})

		records, err := Records(zipPath)
		if err != nil {
			t.Fatalf("Records(%s) error = %v", zipPath, err)
		}
		var recs []Record
		for rec := range records {
			recs = append(recs, rec)
		}
		if len(recs) != 1 || recs[0].SubmissionID != "S123" {
			t.Fatalf("got %+v, want single record S123", recs)
		}
	})

	t.Run("zip with multiple MyEBirdData.csv entries rejected", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "ambiguous.zip")
		writeTestZip(t, zipPath, map[string]string{
			"a/MyEBirdData.csv": csvData,
			"b/MyEBirdData.csv": csvData,
		})

		if _, err := Records(zipPath); err == nil || !strings.Contains(err.Error(), "multiple MyEBirdData.csv") {
			t.Errorf("Records() error = %v, want error mentioning multiple MyEBirdData.csv files", err)
		}
	})

	t.Run("zip containing non-eBird MyEBirdData.csv rejected", func(t *testing.T) {
		zipPath := filepath.Join(t.TempDir(), "foreign.zip")
		writeTestZip(t, zipPath, map[string]string{
			"MyEBirdData.csv": "Name,Date\nAmerican Robin,2023-01-02\n",
		})

		if _, err := Records(zipPath); err == nil || !strings.Contains(err.Error(), "Submission ID") {
			t.Errorf("Records() error = %v, want error mentioning Submission ID", err)
		}
	})
}

func TestRecordsFromDirectory(t *testing.T) {
	csvFor := func(subID, sciName string) string {
		return "Submission ID,Common Name,Scientific Name,Date,Time,Latitude,Longitude,ML Catalog Numbers\n" +
			subID + ",American Robin," + sciName + ",2025-05-01,08:00 AM,40.7,-73.9,123\n"
	}
	setModTime := func(path string, tm time.Time) {
		t.Helper()
		if err := os.Chtimes(path, tm, tm); err != nil {
			t.Fatal(err)
		}
	}

	baseTime := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	t.Run("picks newest eBird export across zip, named csv, and subfolder while ignoring unrelated files", func(t *testing.T) {
		dir := t.TempDir()

		oldCSV := filepath.Join(dir, "MyEBirdData.csv")
		if err := os.WriteFile(oldCSV, []byte(csvFor("S_OLD_CSV", "Turdus migratorius")), 0o600); err != nil {
			t.Fatal(err)
		}
		setModTime(oldCSV, baseTime.Add(1*time.Minute))

		subDir := filepath.Join(dir, "ebird_extracted")
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatal(err)
		}
		subCSV := filepath.Join(subDir, "MyEBirdData.csv")
		if err := os.WriteFile(subCSV, []byte(csvFor("S_SUBDIR", "Turdus migratorius")), 0o600); err != nil {
			t.Fatal(err)
		}
		setModTime(subCSV, baseTime.Add(2*time.Minute))

		numberedCSV := filepath.Join(dir, "MyEBirdData 6.csv")
		if err := os.WriteFile(numberedCSV, []byte(csvFor("S_NUM_CSV", "Turdus migratorius")), 0o600); err != nil {
			t.Fatal(err)
		}
		setModTime(numberedCSV, baseTime.Add(3*time.Minute))

		latestZip := filepath.Join(dir, "ebird_1766367600.zip")
		writeTestZip(t, latestZip, map[string]string{
			"MyEBirdData.csv": csvFor("S_LATEST_ZIP", "Turdus migratorius"),
		})
		setModTime(latestZip, baseTime.Add(4*time.Minute))

		// Even newer unrelated or partial/AppleDouble files must be ignored.
		for _, name := range []string{"other.zip", "notes.csv", "ebird_999.zip.download", "._MyEBirdData.csv", "._ebird_999.zip"} {
			p := filepath.Join(dir, name)
			if err := os.WriteFile(p, []byte("ignore me"), 0o600); err != nil {
				t.Fatal(err)
			}
			setModTime(p, baseTime.Add(10*time.Minute))
		}

		records, err := Records(dir)
		if err != nil {
			t.Fatalf("Records(%s) error = %v", dir, err)
		}
		var recs []Record
		for rec := range records {
			recs = append(recs, rec)
		}
		if len(recs) != 1 || recs[0].SubmissionID != "S_LATEST_ZIP" {
			t.Fatalf("got %+v, want single record S_LATEST_ZIP", recs)
		}

		// Zip reading must stay in memory and not extract a new CSV onto disk.
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Name() == "MyEBirdData.csv" {
				b, _ := os.ReadFile(oldCSV)
				if !strings.Contains(string(b), "S_OLD_CSV") {
					t.Errorf("reading zip modified existing MyEBirdData.csv on disk")
				}
			}
		}
	})

	t.Run("prefers MyEBirdData 6.csv when newer than ebird zip", func(t *testing.T) {
		dir := t.TempDir()
		oldZip := filepath.Join(dir, "ebird_100.zip")
		writeTestZip(t, oldZip, map[string]string{
			"MyEBirdData.csv": csvFor("S_OLD_ZIP", "Corvus brachyrhynchos"),
		})
		setModTime(oldZip, baseTime.Add(1*time.Minute))

		newerCSV := filepath.Join(dir, "MyEBirdData 6.csv")
		if err := os.WriteFile(newerCSV, []byte(csvFor("S_NEW_CSV", "Corvus brachyrhynchos")), 0o600); err != nil {
			t.Fatal(err)
		}
		setModTime(newerCSV, baseTime.Add(2*time.Minute))

		records, err := Records(dir)
		if err != nil {
			t.Fatalf("Records(%s) error = %v", dir, err)
		}
		var recs []Record
		for rec := range records {
			recs = append(recs, rec)
		}
		if len(recs) != 1 || recs[0].SubmissionID != "S_NEW_CSV" {
			t.Fatalf("got %+v, want S_NEW_CSV", recs)
		}
	})

	t.Run("accepts extracted export subfolder directly", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "ebird_extracted")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "MyEBirdData.csv"), []byte(csvFor("S_DIRECT_DIR", "Poecile atricapillus")), 0o600); err != nil {
			t.Fatal(err)
		}

		records, err := Records(dir)
		if err != nil {
			t.Fatalf("Records(%s) error = %v", dir, err)
		}
		var recs []Record
		for rec := range records {
			recs = append(recs, rec)
		}
		if len(recs) != 1 || recs[0].SubmissionID != "S_DIRECT_DIR" {
			t.Fatalf("got %+v, want S_DIRECT_DIR", recs)
		}
	})

	t.Run("prefers subfolder CSV when its modification time is newest", func(t *testing.T) {
		dir := t.TempDir()
		oldZip := filepath.Join(dir, "ebird_100.zip")
		writeTestZip(t, oldZip, map[string]string{
			"MyEBirdData.csv": csvFor("S_OLD_ZIP", "Sitta carolinensis"),
		})
		setModTime(oldZip, baseTime.Add(1*time.Minute))

		subDir := filepath.Join(dir, "ebird_200")
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatal(err)
		}
		subCSV := filepath.Join(subDir, "MyEBirdData.csv")
		if err := os.WriteFile(subCSV, []byte(csvFor("S_SUB_NEWEST", "Sitta carolinensis")), 0o600); err != nil {
			t.Fatal(err)
		}
		setModTime(subCSV, baseTime.Add(5*time.Minute))

		records, err := Records(dir)
		if err != nil {
			t.Fatalf("Records(%s) error = %v", dir, err)
		}
		var recs []Record
		for rec := range records {
			recs = append(recs, rec)
		}
		if len(recs) != 1 || recs[0].SubmissionID != "S_SUB_NEWEST" {
			t.Fatalf("got %+v, want S_SUB_NEWEST", recs)
		}
	})
}

// TestRecordsRejectsBadInput covers the ways the input path goes wrong,
// each of which used to produce either an operating-system message that
// explains nothing or, worse, no error at all.
//
// The checks are on the path and the header rather than on error text: issue #1
// reported "Incorrect function.", which is what Windows returns for reading a
// directory, where Unix says "is a directory" (tech.platformIndependent).
func TestRecordsRejectsBadInput(t *testing.T) {
	dir := t.TempDir()

	emptyDir := filepath.Join(dir, "empty")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	unrelatedDir := filepath.Join(dir, "unrelated")
	if err := os.MkdirAll(unrelatedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unrelatedDir, "notes.csv"), []byte("Name,Date\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(unrelatedDir, "backup.zip"), []byte("not ebird"), 0o600); err != nil {
		t.Fatal(err)
	}

	corruptZip := filepath.Join(dir, "ebird_corrupt.zip")
	if err := os.WriteFile(corruptZip, []byte("PK\x03\x04 not really a zip"), 0o600); err != nil {
		t.Fatal(err)
	}
	missingCSVZip := filepath.Join(dir, "ebird_missing.zip")
	writeTestZip(t, missingCSVZip, map[string]string{
		"README.txt": "not an eBird export",
	})
	// A CSV that parses fine but isn't an eBird export. Without a header check
	// this is the dangerous case: every lookup of a missing column returns
	// index 0, so each record takes its submission ID from the first column.
	foreign := filepath.Join(dir, "something-else.csv")
	if err := os.WriteFile(foreign, []byte("Name,Date\nAmerican Robin,2023-01-02\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name string
		path string
		want string
	}{
		// The expected text is birdsync's own remedy, not a word that might
		// appear in the operating system's message by luck. Matching
		// "directory" alone passes on Unix, whose error says "is a directory",
		// and fails on Windows, whose error says "Incorrect function." — which
		// is the bug being fixed.
		{"empty directory", emptyDir, "MyEBirdData.csv"},
		{"directory without eBird export", unrelatedDir, "ebird_*.zip"},
		{"corrupt zip archive", corruptZip, "opening zip archive"},
		{"zip without MyEBirdData.csv", missingCSVZip, "does not contain MyEBirdData.csv"},
		{"not an eBird export", foreign, "Submission ID"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Records(tt.path)
			if err == nil {
				t.Fatalf("Records(%s) returned no error", tt.path)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Error %q doesn't mention %q, so it doesn't tell the user what to fix (product.unusableInputExplained)",
					err, tt.want)
			}
		})
	}
}

// TestDownloadMLAssetCleansUpOnError checks that a failed download leaves
// nothing behind. Every early return used to abandon the temp file, and on
// Windows its open handle too — which is what issue #1 reported as "The process
// cannot access the file because it is being used by another process".
//
// The failure is forced by promising more body than the server delivers, so
// io.Copy fails partway: the path where a file has been created and partly
// written is exactly the one that leaked.
func TestDownloadMLAssetCleansUpOnError(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp) // os.CreateTemp("") honors this on Unix

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Length", "10000")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("truncated"))
		// Flush before aborting. Without this the response never reaches the
		// client, which then fails during Do() before any temp file exists —
		// and the test passes while exercising nothing.
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler) // cut the connection mid-body
	}))
	defer server.Close()
	server.Config.ErrorLog = log.New(io.Discard, "", 0) // the abort is expected

	if _, _, err := downloadMLAsset(server.URL, "12345"); err == nil {
		t.Fatal("downloadMLAsset() with a truncated body returned no error")
	}

	left, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range left {
		t.Errorf("Left %s behind in the temp directory after a failed download (tech.tempFilesDeleted)", e.Name())
	}
}

func TestDownloadMLAsset_SoundSizeLimit(t *testing.T) {
	const limit int64 = 1024

	t.Run("sound with Content-Length over limit rejected without downloading", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		const assetID = "70001"
		const declaredSize int64 = 60 << 20

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/asset/" + assetID + "/2400":
				http.NotFound(w, r)
			case "/asset/" + assetID + "/mp3":
				w.Header().Set("Content-Type", "audio/mpeg3")
				w.Header().Set("Content-Length", strconv.FormatInt(declaredSize, 10))
				w.WriteHeader(http.StatusOK)
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()

		_, _, err := downloadMLAssetWithLimit(server.URL, assetID, limit)
		if err == nil {
			t.Fatal("downloadMLAssetWithLimit() = nil, want *AssetTooLargeError")
		}
		var tooLarge *AssetTooLargeError
		if !errors.As(err, &tooLarge) {
			t.Fatalf("error = %T (%v), want *AssetTooLargeError", err, err)
		}
		if !tooLarge.Permanent() {
			t.Error("AssetTooLargeError.Permanent() = false, want true")
		}
		if tooLarge.AssetID != assetID || tooLarge.Size != declaredSize || tooLarge.Limit != limit {
			t.Errorf("got %+v, want AssetID=%s Size=%d Limit=%d", tooLarge, assetID, declaredSize, limit)
		}
		if !strings.Contains(err.Error(), assetID) || !strings.Contains(err.Error(), strconv.FormatInt(declaredSize, 10)) {
			t.Errorf("error %q should name asset ID and byte size", err)
		}
		left, _ := os.ReadDir(tmp)
		if len(left) != 0 {
			t.Errorf("left %d temp file(s) behind after Content-Length rejection", len(left))
		}
	})

	t.Run("chunked sound over limit aborts copy and cleans up temp file", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		const assetID = "70002"

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/asset/" + assetID + "/2400":
				http.NotFound(w, r)
			case "/asset/" + assetID + "/mp3":
				w.Header().Set("Content-Type", "audio/mpeg3")
				w.WriteHeader(http.StatusOK)
				// Flushing forces chunked transfer encoding (Content-Length == -1).
				w.(http.Flusher).Flush()
				w.Write(bytes.Repeat([]byte("a"), int(limit)+512))
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()

		_, _, err := downloadMLAssetWithLimit(server.URL, assetID, limit)
		var tooLarge *AssetTooLargeError
		if !errors.As(err, &tooLarge) {
			t.Fatalf("error = %v, want *AssetTooLargeError", err)
		}
		if !strings.Contains(err.Error(), assetID) {
			t.Errorf("error %q should name asset ID", err)
		}
		left, _ := os.ReadDir(tmp)
		if len(left) != 0 {
			t.Errorf("left %d temp file(s) behind after chunked size rejection", len(left))
		}
	})

	t.Run("sound at exact limit succeeds", func(t *testing.T) {
		const assetID = "70003"
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/asset/" + assetID + "/2400":
				http.NotFound(w, r)
			case "/asset/" + assetID + "/mp3":
				w.Header().Set("Content-Type", "audio/mpeg3")
				w.WriteHeader(http.StatusOK)
				w.Write(bytes.Repeat([]byte("b"), int(limit)))
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()

		filename, isPhoto, err := downloadMLAssetWithLimit(server.URL, assetID, limit)
		if err != nil {
			t.Fatalf("downloadMLAssetWithLimit() at exact limit error = %v", err)
		}
		defer os.Remove(filename)
		if isPhoto {
			t.Error("expected isPhoto=false")
		}
	})

	t.Run("photo over sound limit is unaffected", func(t *testing.T) {
		const assetID = "70004"
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/asset/"+assetID+"/2400" {
				w.Header().Set("Content-Type", "image/jpeg")
				w.WriteHeader(http.StatusOK)
				w.Write(bytes.Repeat([]byte("p"), int(limit)+512))
				return
			}
			http.NotFound(w, r)
		}))
		defer server.Close()

		filename, isPhoto, err := downloadMLAssetWithLimit(server.URL, assetID, limit)
		if err != nil {
			t.Fatalf("downloadMLAssetWithLimit() for photo error = %v", err)
		}
		defer os.Remove(filename)
		if !isPhoto {
			t.Error("expected isPhoto=true")
		}
	})
}
