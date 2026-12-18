// BEGIN OPENVIDU BLOCK
package source

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// A track subscribed after joinRoom starts connecting and before the wait for the subscriptions starts is counted by that
// wait, which then does not last its 3 seconds.
func TestSubscriptionBeforeTheWaitIsCounted(t *testing.T) {
	s := testSDKSource(t)
	s.awaitSubscriptionsFromNow()

	// what onTrackSubscribed and handleSubscribe do for a track subscribed while the SDK connects
	early := s.getInitResultChan()
	require.NotNil(t, early)
	s.sendInitResult(early, "TR_early", nil)

	// and for one subscribed during the wait
	go func() {
		time.Sleep(50 * time.Millisecond)
		s.sendInitResult(s.getInitResultChan(), "TR_late", nil)
	}()

	start := time.Now()
	require.NoError(t, s.awaitExpected(2))
	require.Less(t, time.Since(start), time.Second)
	require.Nil(t, s.getInitResultChan(), "the wait is over: no channel for the subscriptions made after it")
}

// Upstream's wait, which this replaces for the requests that subscribe while they connect: the result of a track subscribed
// before the wait has no channel, and the wait lasts its 3 seconds.
func TestSubscriptionBeforeTheWaitWithoutTheChannel(t *testing.T) {
	s := testSDKSource(t)

	require.Nil(t, s.getInitResultChan())
	s.sendInitResult(s.getInitResultChan(), "TR_early", nil)

	start := time.Now()
	require.NoError(t, s.awaitExpected(1))
	require.GreaterOrEqual(t, time.Since(start), 3*time.Second)
}

// An early subscription that fails makes the request fail, as one that fails during the wait.
func TestFailedSubscriptionBeforeTheWait(t *testing.T) {
	s := testSDKSource(t)
	s.awaitSubscriptionsFromNow()

	failure := errors.New("no writer for this track")
	s.sendInitResult(s.getInitResultChan(), "TR_early", failure)

	require.ErrorIs(t, s.awaitExpected(2), failure)
}

// A request that subscribes inside its wait (Track, Track Composite) has no early channel and gets upstream's.
func TestWaitWithoutEarlySubscriptions(t *testing.T) {
	s := testSDKSource(t)

	ch := s.startAwaitingTracks(2)
	require.Equal(t, 2, cap(ch))

	s.stopAwaitingTracks()
	require.Nil(t, s.getInitResultChan())
}

// END OPENVIDU BLOCK
