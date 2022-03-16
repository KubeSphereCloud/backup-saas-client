package swagger

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/antihax/optional"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type WatchOpts struct {
	TimeoutSeconds      optional.Int64
	ResourceVersion     optional.String
	AllowWatchBookmarks optional.Bool
}

type WatchInterface interface {
	Stop()

	ResultChan() <-chan WatchEvent
}

type EventType string

var WatchEventTypes = struct {
	Added, Modified, Deleted, Bookmark, Error EventType
}{"ADDED", "MODIFIED", "DELETED", "BOOKMARK", "ERROR"}

type WatchEvent struct {
	Type   EventType
	Object interface{}
}

// WatchDecoder is responsible for unmarshal []byte into the object
type WatchDecoder func([]byte) (interface{}, error)

type StreamWatcher struct {
	sync.Mutex
	reader  io.ReadCloser
	decoder WatchDecoder
	result  chan WatchEvent
	done    chan struct{}
}

func NewStreamWatcher(r io.ReadCloser, d WatchDecoder) *StreamWatcher {
	sw := &StreamWatcher{
		reader:  r,
		decoder: d,
		result:  make(chan WatchEvent),
		done:    make(chan struct{}),
	}
	go sw.receive()
	return sw
}

// ResultChan implements WatchInterface.
func (sw *StreamWatcher) ResultChan() <-chan WatchEvent {
	return sw.result
}

// Stop implements WatchInterface.
func (sw *StreamWatcher) Stop() {
	// Call Close() exactly once by locking and setting a flag.
	sw.Lock()
	defer sw.Unlock()
	// closing a closed channel always panics, therefore check before closing
	select {
	case <-sw.done:
	default:
		close(sw.done)
		sw.reader.Close()
	}
}

// this is a copy of isExpiredError and isTooLargeResourceVersionError from
// https://github.com/kubernetes/client-go/blob/master/tools/cache/reflector.go#L585
func IsInvalidResourceVersionError(err error) bool {
	if apierrors.IsResourceExpired(err) || apierrors.IsGone(err) {
		return true
	}

	if apierrors.HasStatusCause(err, metav1.CauseTypeResourceVersionTooLarge) {
		return true
	}
	// In Kubernetes 1.17.0-1.18.5, the api server doesn't set the error status cause to
	// metav1.CauseTypeResourceVersionTooLarge to indicate that the requested minimum resource
	// version is larger than the largest currently available resource version. To ensure backward
	// compatibility with these server versions we also need to detect the error based on the content
	// of the error message field.
	if !apierrors.IsTimeout(err) {
		return false
	}
	apierr, ok := err.(apierrors.APIStatus)
	if !ok || apierr == nil || apierr.Status().Details == nil {
		return false
	}
	for _, cause := range apierr.Status().Details.Causes {
		// Matches the message returned by api server 1.17.0-1.18.5 for this error condition
		if cause.Message == "Too large resource version" {
			return true
		}
	}
	return false
}

// receive reads result from the decoder in a loop and sends down the result channel.
func (sw *StreamWatcher) receive() {
	var err error
	var got metav1.WatchEvent

	defer close(sw.result)
	defer sw.Stop()

	jsonDecoder := json.NewDecoder(sw.reader)
	for {
		if err = jsonDecoder.Decode(&got); err != nil {
			switch err {
			case io.EOF:
			// watch closed normally
			default:
				sw.result <- WatchEvent{
					Type:   WatchEventTypes.Error,
					Object: fmt.Errorf("unable to decode an event from the watch stream: %v", err),
				}
			}
			return
		}
		var obj interface{}
		switch got.Type {
		case string(WatchEventTypes.Added), string(WatchEventTypes.Modified), string(WatchEventTypes.Deleted), string(WatchEventTypes.Bookmark):
			if obj, err = sw.decoder(got.Object.Raw); err != nil {
				sw.result <- WatchEvent{
					Type:   WatchEventTypes.Error,
					Object: fmt.Errorf("unable to decode an object from the watch stream: %v", err),
				}
				return
			}
		case string(WatchEventTypes.Error):
			if status, err := errorDecoder(got.Object.Raw); err != nil {
				sw.result <- WatchEvent{
					Type:   WatchEventTypes.Error,
					Object: fmt.Errorf("unable to decode an status from the watch stream: %v", err),
				}
				return
			} else {
				obj = apierrors.FromObject(status)
			}
		default:
			sw.result <- WatchEvent{
				Type:   WatchEventTypes.Error,
				Object: fmt.Errorf("invalid event type %s from the watch stream", got.Type),
			}
			return
		}

		select {
		case <-sw.done:
			return
		case sw.result <- WatchEvent{
			Type:   EventType(got.Type),
			Object: obj,
		}:
		}
	}
}

func errorDecoder(b []byte) (*metav1.Status, error) {
	status := &metav1.Status{}
	if err := json.Unmarshal(b, status); err != nil {
		return nil, err
	}
	return status, nil
}
