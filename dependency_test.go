// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The go-steamworks Authors

package steamworks

import "testing"

// modwars-workspace epic #1090: a Campaign item names its Map items as its
// dependencies, so the Workshop page lists them (ISteamUGC AddDependency
// and RemoveDependency, with their call results).

func TestSteamUGC_AddAndRemoveDependencyPassTheItems(t *testing.T) {
	type pair struct{ parent, child PublishedFileId_t }
	var added, removed []pair
	swap(t, &ptrAPI_ISteamUGC_AddDependency, func(self uintptr, parent, child PublishedFileId_t) SteamAPICall_t {
		added = append(added, pair{parent, child})
		return 71
	})
	swap(t, &ptrAPI_ISteamUGC_RemoveDependency, func(self uintptr, parent, child PublishedFileId_t) SteamAPICall_t {
		removed = append(removed, pair{parent, child})
		return 72
	})
	if call := ugc.AddDependency(100, 200); call != 71 || len(added) != 1 || added[0] != (pair{100, 200}) {
		t.Errorf("AddDependency: call %d, passed %v", call, added)
	}
	if call := ugc.RemoveDependency(100, 300); call != 72 || len(removed) != 1 || removed[0] != (pair{100, 300}) {
		t.Errorf("RemoveDependency: call %d, passed %v", call, removed)
	}
}

func TestPollCallbacks_ReadsTheDependencyResults(t *testing.T) {
	added := structOf(dependencyResultFields, int32(EResultOK), uint64(100), uint64(200))
	removed := structOf(dependencyResultFields, int32(EResultFail), uint64(100), uint64(300))
	steamAnswers(t, map[SteamAPICall_t][]byte{7: added, 8: removed})
	var found Callbacks
	found.take(callCompleted(7, addDependencyResultCallbackID, uint32(len(added))))
	found.take(callCompleted(8, removeDependencyResultCallbackID, uint32(len(removed))))

	want := DependencyResult{Result: EResultOK, PublishedFileID: 100, ChildPublishedFileID: 200}
	if len(found.AddedDependencies) != 1 || found.AddedDependencies[0] != (CallResult[DependencyResult]{7, want}) {
		t.Errorf("AddedDependencies %+v", found.AddedDependencies)
	}
	want = DependencyResult{Result: EResultFail, PublishedFileID: 100, ChildPublishedFileID: 300}
	if len(found.RemovedDependencies) != 1 || found.RemovedDependencies[0] != (CallResult[DependencyResult]{8, want}) {
		t.Errorf("RemovedDependencies %+v", found.RemovedDependencies)
	}
	if len(found.FailedCalls) != 0 {
		t.Errorf("FailedCalls %v", found.FailedCalls)
	}

	// A result too small for its kind is a failed call.
	steamAnswers(t, map[SteamAPICall_t][]byte{9: {1, 2}})
	found = Callbacks{}
	found.take(callCompleted(9, addDependencyResultCallbackID, 2))
	if len(found.FailedCalls) != 1 || found.FailedCalls[0] != 9 || len(found.AddedDependencies) != 0 {
		t.Errorf("a short result: %+v", found)
	}
}

// AddUGCDependencyResult_t and RemoveUGCDependencyResult_t: m_eResult,
// m_nPublishedFileId, m_nChildPublishedFileId.
func TestLayout_DependencyResult(t *testing.T) {
	if l := layoutOf(dependencyResultFields, 4); l.offsets[1] != 4 || l.offsets[2] != 12 || l.size != 20 {
		t.Errorf("pack 4: %+v", l)
	}
	if l := layoutOf(dependencyResultFields, 8); l.offsets[1] != 8 || l.offsets[2] != 16 || l.size != 24 {
		t.Errorf("pack 8: %+v", l)
	}
	for _, pack := range []int{4, 8} {
		l := layoutOf(dependencyResultFields, pack)
		b := make([]byte, l.size)
		put(b, l.offsets[0], int32(EResultOK))
		put(b, l.offsets[1], uint64(3000000001))
		put(b, l.offsets[2], uint64(3000000002))
		got, ok := decodeDependencyResult(b, pack)
		if !ok || got != (DependencyResult{Result: EResultOK, PublishedFileID: 3000000001, ChildPublishedFileID: 3000000002}) {
			t.Errorf("pack %d: %+v, %v", pack, got, ok)
		}
		if _, ok := decodeDependencyResult(b[:l.size-1], pack); ok {
			t.Errorf("pack %d: a short buffer was read", pack)
		}
	}
}
