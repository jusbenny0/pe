// Copyright 2018 Saferwall. All rights reserved.
// Use of this source code is governed by Apache v2 license
// license that can be found in the LICENSE file.

package pe

import (
	"reflect"
	"testing"
)

type TestRsrcDir struct {
	Level1ImgRsrcDir   ImageResourceDirectory
	Level2Index        int
	Level2ImgRsrcDir   ImageResourceDirectory
	Level3Index        int
	Level3ImgRsrcDir   ImageResourceDirectory
	Level3RsrcDirEntry ResourceDirectoryEntry
	Level4Index        int
	Level4RsrcDirEntry ResourceDirectoryEntry
}

func TestParseResourceDirectory(t *testing.T) {

	tests := []struct {
		in  string
		out TestRsrcDir
	}{
		{
			getAbsoluteFilePath("test/putty.exe"),
			TestRsrcDir{
				Level1ImgRsrcDir: ImageResourceDirectory{
					Characteristics:      0x0,
					TimeDateStamp:        0x0,
					MajorVersion:         0x0,
					MinorVersion:         0x0,
					NumberOfNamedEntries: 0x0,
					NumberOfIDEntries:    0x6,
				},
				Level2Index: 0x3,
				Level2ImgRsrcDir: ImageResourceDirectory{
					Characteristics:      0x0,
					TimeDateStamp:        0x0,
					MajorVersion:         0x0,
					MinorVersion:         0x0,
					NumberOfNamedEntries: 0x0,
					NumberOfIDEntries:    0x1,
				},
				Level3Index: 0x0,
				Level3ImgRsrcDir: ImageResourceDirectory{
					Characteristics:      0x0,
					TimeDateStamp:        0x0,
					MajorVersion:         0x0,
					MinorVersion:         0x0,
					NumberOfNamedEntries: 0x0,
					NumberOfIDEntries:    0x1,
				},
				Level4Index: 0x0,
				Level4RsrcDirEntry: ResourceDirectoryEntry{
					Struct: ImageResourceDirectoryEntry{
						Name:         0x409,
						OffsetToData: 0x460,
					},
					Name:          "",
					ID:            0x409,
					IsResourceDir: false,
					Data: ResourceDataEntry{
						Lang:    0x9,
						SubLang: 0x1,
						Struct: ImageResourceDataEntry{
							OffsetToData: 0x124838,
							Size:         0x324,
							CodePage:     0x0,
							Reserved:     0x0,
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			ops := Options{Fast: true}
			file, err := New(tt.in, &ops)
			if err != nil {
				t.Fatalf("New(%s) failed, reason: %v", tt.in, err)
			}

			err = file.Parse()
			if err != nil {
				t.Fatalf("Parse(%s) failed, reason: %v", tt.in, err)
			}

			var va, size uint32
			if file.Is64 {
				oh64 := file.NtHeader.OptionalHeader.(ImageOptionalHeader64)
				dirEntry := oh64.DataDirectory[ImageDirectoryEntryResource]
				va = dirEntry.VirtualAddress
				size = dirEntry.Size
			} else {
				oh32 := file.NtHeader.OptionalHeader.(ImageOptionalHeader32)
				dirEntry := oh32.DataDirectory[ImageDirectoryEntryResource]
				va = dirEntry.VirtualAddress
				size = dirEntry.Size
			}

			err = file.parseResourceDirectory(va, size)
			if err != nil {
				t.Fatalf("parseResourceDirectory(%s) failed, reason: %v", tt.in, err)
			}

			rsrc := file.Resources
			if rsrc.Struct != tt.out.Level1ImgRsrcDir {
				t.Fatalf("level 1 resource directory assertion failed, got %v, want %v",
					rsrc.Struct, tt.out.Level1ImgRsrcDir)
			}

			rsrcDirLevel2 := rsrc.Entries[tt.out.Level2Index].Directory
			if rsrcDirLevel2.Struct != tt.out.Level2ImgRsrcDir {
				t.Fatalf("level 2 resource directory assertion failed, got %v, want %v",
					rsrc.Struct, tt.out.Level2ImgRsrcDir)
			}

			rsrcDirLevel3 := rsrcDirLevel2.Entries[tt.out.Level3Index].Directory
			if rsrcDirLevel3.Struct != tt.out.Level3ImgRsrcDir {
				t.Fatalf("level 3 resource directory assertion failed, got %v, want %v",
					rsrc.Struct, tt.out.Level3ImgRsrcDir)
			}

			rsrcDirEntry := rsrcDirLevel3.Entries[tt.out.Level4Index]
			if !reflect.DeepEqual(rsrcDirEntry, tt.out.Level4RsrcDirEntry) {
				t.Fatalf("level 3 resource directory entry assertion failed, got %v, want %v",
					rsrc.Struct, tt.out.Level3ImgRsrcDir)
			}
		})
	}
}

func TestResourceTypeString(t *testing.T) {

	tests := []struct {
		in  ResourceType
		out string
	}{
		{
			RTCursor,
			"Cursor",
		},
		{
			ResourceType(0xff),
			"?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.out, func(t *testing.T) {

			rsrcTypeString := tt.in.String()
			if rsrcTypeString != tt.out {
				t.Fatalf("resource type string conversion failed, got %v, want %v",
					rsrcTypeString, tt.out)
			}
		})
	}
}

func TestResourceLangString(t *testing.T) {

	tests := []struct {
		in  ResourceLang
		out string
	}{
		{

			LangArabic,
			"Arabic (ar)",
		},
		{
			ResourceLang(0x0004),
			"Chinese (zh)",
		},
		{
			ResourceLang(0xffff),
			"?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.out, func(t *testing.T) {

			rsrcLangString := tt.in.String()
			if rsrcLangString != tt.out {
				t.Fatalf("resource language string conversion failed, got %v, want %v",
					rsrcLangString, tt.out)
			}
		})
	}
}

func TestResourceSubLangString(t *testing.T) {

	tests := []struct {
		in  ResourceSubLang
		out string
	}{
		{

			SubLangArabicMorocco,
			"Arabic Morocco (ar-MA)",
		},
		{
			ResourceSubLang(0xffff),
			"?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.out, func(t *testing.T) {

			rsrcSubLangString := tt.in.String()
			if rsrcSubLangString != tt.out {
				t.Fatalf("resource sub-language string conversion failed, got %v, want %v",
					rsrcSubLangString, tt.out)
			}
		})
	}
}

func TestPrettyResourceLang(t *testing.T) {

	type resourceLang struct {
		lang    ResourceLang
		subLang int
	}

	tests := []struct {
		in  resourceLang
		out string
	}{
		{
			resourceLang{
				lang:    LangEnglish,
				subLang: 0x1,
			},
			"English United States (en-US)",
		},
		{
			resourceLang{
				lang:    ResourceLang(0xff),
				subLang: 0x1,
			},
			"?",
		},
		// Chinese (primary 0x0004): zh-TW (0x0404), zh-CN (0x0804), zh-HK (0x0C04), zh-SG (0x1004), zh-MO (0x1404)
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x1},
			"Chinese (Traditional) Taiwan (zh-TW)",
		},
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x2},
			"Chinese (Simplified) People's Republic Of China (zh-CN)",
		},
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x3},
			"Chinese (Traditional) Hong Kong S.a.r. (zh-HK)",
		},
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x4},
			"Chinese (Simplified) Singapore (zh-SG)",
		},
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x5},
			"Chinese (Traditional) Macao S.a.r. (zh-MO)",
		},
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x1e},
			"Chinese (Simplified) (zh-Hans)",
		},
		{
			resourceLang{lang: ResourceLang(0x04), subLang: 0x1f},
			"Chinese (Traditional) (zh-Hant)",
		},
		// Norwegian (primary 0x0014): nb-NO (0x0414), nn-NO (0x0814)
		{
			resourceLang{lang: ResourceLang(0x14), subLang: 0x1},
			"Norwegian (Bokmal) Norway (nb-NO)",
		},
		{
			resourceLang{lang: ResourceLang(0x14), subLang: 0x2},
			"Norwegian (Nynorsk) Norway (nn-NO)",
		},
		// Catalan / Valencian (primary 0x0003): ca-ES-valencia (0x0803)
		{
			resourceLang{lang: LangCatalan, subLang: 0x2},
			"Valencian Spain (ca-ESvalencia)",
		},
		// Croatian / Serbian / Bosnian (primary 0x001A)
		{
			resourceLang{lang: LangCroatian, subLang: 0x2},
			"Serbian (Latin) Serbia And Montenegro (Former) (sr-Latn-CS)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0x3},
			"Serbian (Cyrillic) Serbia And Montenegro (Former) (sr-Cyrl-CS)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0x5},
			"Bosnian (Latin) Bosnia And Herzegovina (bs-Latn-BA)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0x6},
			"Serbian (Latin) Bosnia And Herzegovina (sr-Latn-BA)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0x7},
			"Serbian (Cyrillic) Bosnia And Herzegovina (sr-Cyrl-BA)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0x8},
			"Bosnian (Cyrillic) Bosnia And Herzegovina (bs-Cyrl-BA)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0x9},
			"Serbian (Latin) Serbia (sr-Latn-RS)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0xa},
			"Serbian (Cyrillic) Serbia (sr-Cyrl-RS)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0xb},
			"Serbian (Latin) Montenegro (sr-Latn-ME)",
		},
		{
			resourceLang{lang: LangCroatian, subLang: 0xc},
			"Serbian (Cyrillic) Montenegro (sr-Cyrl-ME)",
		},
		// Azerbaijani (primary 0x002C): az-Cyrl-AZ (0x082C)
		{
			resourceLang{lang: LangAzerbaijaniLatin, subLang: 0x2},
			"Azerbaijani (Cyrillic) Azerbaijan (az-Cyrl-AZ)",
		},
		// Lower Sorbian (primary 0x002E): dsb-DE (0x082E)
		{
			resourceLang{lang: LangUpperSorbian, subLang: 0x2},
			"Lower Sorbian Germany (dsb-DE)",
		},
		// Sami (primary 0x003B): smj/sma/sms/smn
		{
			resourceLang{lang: LangSamiNorthern, subLang: 0x4},
			"Sami (Lule) Norway (smj-NO)",
		},
		{
			resourceLang{lang: LangSamiNorthern, subLang: 0x5},
			"Sami (Lule) Sweden (smj-SE)",
		},
		{
			resourceLang{lang: LangSamiNorthern, subLang: 0x6},
			"Sami (Southern) Norway (sma-NO)",
		},
		{
			resourceLang{lang: LangSamiNorthern, subLang: 0x7},
			"Sami (Southern) Sweden (sma-SE)",
		},
		{
			resourceLang{lang: LangSamiNorthern, subLang: 0x8},
			"Sami (Skolt) Finland (sms-FI)",
		},
		{
			resourceLang{lang: LangSamiNorthern, subLang: 0x9},
			"Sami (Inari) Finland (smn-FI)",
		},
		// Uzbek (primary 0x0043): uz-Cyrl-UZ (0x0843)
		{
			resourceLang{lang: LangUzbekLatin, subLang: 0x2},
			"Uzbek (Cyrillic) Uzbekistan (uz-Cyrl-UZ)",
		},
		// Dzongkha (primary 0x0051): dz-BT (0x0C51)
		{
			resourceLang{lang: LangTibetan, subLang: 0x3},
			"Dzongkha Bhutan (dz-BT)",
		},
		// Previously misplaced entries must not return another language
		{
			resourceLang{lang: LangDutch, subLang: 0x3},
			"?",
		},
		{
			resourceLang{lang: LangCherokee, subLang: 0x0},
			"?",
		},
		{
			resourceLang{lang: LangAssamese, subLang: 0x2},
			"?",
		},
		{
			resourceLang{lang: LangBelarusian, subLang: 0x8},
			"?",
		},
		{
			resourceLang{lang: LangScottishGaelic, subLang: 0xa},
			"?",
		},
		{
			resourceLang{lang: LangUyghur, subLang: 0x2},
			"?",
		},
		// Existing exported non-primary constants keep working
		{
			resourceLang{lang: LangChineseSimplified, subLang: 0x2},
			"Chinese (Simplified) People's Republic Of China (zh-CN)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.out, func(t *testing.T) {

			prettyRsrcLang := PrettyResourceLang(tt.in.lang, tt.in.subLang)
			if prettyRsrcLang != tt.out {
				t.Fatalf("pretty resource language failed, got %v, want %v",
					prettyRsrcLang, tt.out)
			}
		})
	}
}

func TestPrettyResourceLangFromPE(t *testing.T) {
	file, err := New(getAbsoluteFilePath("test/PSCRIPT5.DLL"), &Options{})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if err := file.Parse(); err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	want := map[uint32]string{
		0x0404: "Chinese (Traditional) Taiwan (zh-TW)",
		0x0804: "Chinese (Simplified) People's Republic Of China (zh-CN)",
		0x0414: "Norwegian (Bokmal) Norway (nb-NO)",
	}
	got := make(map[uint32]string)
	for _, typeEntry := range file.Resources.Entries {
		if typeEntry.ID != VersionResourceType {
			continue
		}
		for _, nameEntry := range typeEntry.Directory.Entries {
			for _, langEntry := range nameEntry.Directory.Entries {
				if _, ok := want[langEntry.ID]; ok {
					got[langEntry.ID] = PrettyResourceLang(langEntry.Data.Lang, int(langEntry.Data.SubLang))
				}
			}
		}
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("LANGID 0x%04x: got %q, want %q", id, got[id], w)
		}
	}
}
