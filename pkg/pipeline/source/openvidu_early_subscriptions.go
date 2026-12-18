// BEGIN OPENVIDU BLOCK
package source

// maxEarlySubscriptionResults is how many subscription results fit in the channel that joinRoom creates before connecting. A
// result that finds it full is not counted (sendInitResult logs it), as none of these was before.
const maxEarlySubscriptionResults = 1024

// awaitSubscriptionsFromNow gives the subscriptions made from now on a channel to report their result to. joinRoom calls it
// before the SDK connects, for the requests that subscribe to every track they want as soon as they learn of it (those with
// OnTrackPublished), which starts while the SDK connects. Upstream creates that channel when it starts waiting for those
// subscriptions (awaitExpected), once the SDK is connected and the participants and tracks the request names are there, so a
// track subscribed before that had no channel to report to. The wait then lasted its whole 3 seconds with every track ready,
// and the pipeline dropped the packets that had waited longer than old_packet_threshold: the first 0.8 seconds of each track
// with the default. It takes the media of a track to come within milliseconds of the connection, which the mediasoup engine
// does: about one SDK egress in ten in our tests, and none with pion. An early subscription that fails now fails the request,
// as one made during the wait does.
//
// startAwaitingTracks hands this channel over to the wait instead of creating one, and stopAwaitingTracks removes it, which
// joinRoom also does when it returns (awaitExpected does not start a wait when it expects no track).
func (s *SDKSource) awaitSubscriptionsFromNow() {
	ch := make(chan subscriptionResult, maxEarlySubscriptionResults)
	s.initResultChan.Store(&ch)
}

// earlySubscriptionResults returns the channel of awaitSubscriptionsFromNow, nil when the request has none
func (s *SDKSource) earlySubscriptionResults() <-chan subscriptionResult {
	if ptr := s.initResultChan.Load(); ptr != nil {
		return *ptr
	}
	return nil
}

// END OPENVIDU BLOCK
