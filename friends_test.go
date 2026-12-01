// SPDX-License-Identifier: Apache-2.0

package steamworks

import (
	"fmt"
	"testing"
)

// The friends list (modwars-workspace issue #994): the count and each
// friend go to Steam with the ISteamFriends pointer and the flags, and
// Friends reads them all.
func TestFriends_ReadsEveryFriend(t *testing.T) {
	savedCount, savedIndex, savedName := ptrAPI_ISteamFriends_GetFriendCount, ptrAPI_ISteamFriends_GetFriendByIndex, ptrAPI_ISteamFriends_GetFriendPersonaName
	t.Cleanup(func() {
		ptrAPI_ISteamFriends_GetFriendCount, ptrAPI_ISteamFriends_GetFriendByIndex, ptrAPI_ISteamFriends_GetFriendPersonaName = savedCount, savedIndex, savedName
	})
	ids := []CSteamID{76561198000000001, 0, 76561198000000003}
	var calls []string
	ptrAPI_ISteamFriends_GetFriendCount = func(self uintptr, flags int32) int32 {
		calls = append(calls, fmt.Sprintf("count %d %d", self, flags))
		return int32(len(ids))
	}
	ptrAPI_ISteamFriends_GetFriendByIndex = func(self uintptr, index, flags int32) CSteamID {
		calls = append(calls, fmt.Sprintf("index %d %d %d", self, index, flags))
		return ids[index]
	}
	ptrAPI_ISteamFriends_GetFriendPersonaName = func(self uintptr, friend CSteamID) string {
		return fmt.Sprintf("name of %d via %d", friend, self)
	}

	friends := steamFriends(7)
	got := Friends(friends, EFriendFlagImmediate)
	// The friend Steam gave no id for is left out.
	if len(got) != 2 || got[0] != ids[0] || got[1] != ids[2] {
		t.Errorf("Friends = %v", got)
	}
	want := []string{"count 7 4", "index 7 0 4", "index 7 1 4", "index 7 2 4"}
	if fmt.Sprint(calls) != fmt.Sprint(want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if name := friends.GetFriendPersonaName(ids[0]); name != "name of 76561198000000001 via 7" {
		t.Errorf("GetFriendPersonaName = %q", name)
	}

	// No friends, and a count Steam could not give.
	for _, count := range []int32{0, -1} {
		ptrAPI_ISteamFriends_GetFriendCount = func(uintptr, int32) int32 { return count }
		if got := Friends(friends, EFriendFlagImmediate); got != nil {
			t.Errorf("count %d: Friends = %v", count, got)
		}
	}
}

func TestFriends_FlatNames(t *testing.T) {
	for got, want := range map[string]string{
		flatAPI_ISteamFriends_GetFriendCount:       "SteamAPI_ISteamFriends_GetFriendCount",
		flatAPI_ISteamFriends_GetFriendByIndex:     "SteamAPI_ISteamFriends_GetFriendByIndex",
		flatAPI_ISteamFriends_GetFriendPersonaName: "SteamAPI_ISteamFriends_GetFriendPersonaName",
	} {
		if got != want {
			t.Errorf("flat name = %q, want %q", got, want)
		}
	}
	if EFriendFlagImmediate != 0x04 {
		t.Errorf("EFriendFlagImmediate = %d", EFriendFlagImmediate)
	}
}
