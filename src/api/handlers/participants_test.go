package handlers

import "testing"

func TestNewAttendeeMessage(t *testing.T) {
	cases := []struct {
		username, ticketName, want string
	}{
		{"player1", "Weekend", "New Attendee: player1 - Weekend"},
		{"player1", "2x Weekend, Day Pass", "New Attendee: player1 - 2x Weekend, Day Pass"},
		{"player1", "", "New Attendee: player1"},
		{"player1", "  ", "New Attendee: player1"},
	}
	for _, c := range cases {
		if got := newAttendeeMessage(c.username, c.ticketName); got != c.want {
			t.Errorf("newAttendeeMessage(%q, %q) = %q, want %q", c.username, c.ticketName, got, c.want)
		}
	}
}
