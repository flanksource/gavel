package client

import (
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The events that an SSH client keeps", func() {
	It("drop the oldest lines over the limit, in one event that the next one follows", func() {
		l := newJobLog(100 * (eventCost + 10))
		l.append(EventState, []byte("{}"))
		for range 1000 {
			l.append(EventStderr, []byte(strings.Repeat("e", 10)))
		}
		l.append(EventStdout, []byte(strings.Repeat("r", 1<<20)))
		l.append(EventDone, []byte("{}"))
		l.end(nil)

		f := &follower{emit: func(Event) error { return nil }}
		var events []Event
		for {
			batch, _, ended, err := l.after(f.after)
			Expect(err).NotTo(HaveOccurred())
			for _, event := range batch {
				Expect(f.deliver(event)).To(Succeed())
			}
			events = append(events, batch...)
			if ended {
				break
			}
		}
		Expect(len(events)).To(BeNumerically("~", 90, 15))
		Expect(events[0].Name).To(Equal(EventState))
		Expect(events[1].Name).To(Equal(EventTruncated))
		dropped := events[1].Sequence - 1
		Expect(events[1].Data).To(MatchJSON(strings.NewReplacer("N", strconv.FormatInt(dropped, 10), "B", strconv.FormatInt(10*dropped, 10)).Replace(`{"events":N,"bytes":B}`)))
		Expect(events[len(events)-2]).To(And(HaveField("Name", EventStdout), HaveField("Data", HaveLen(1<<20))))
		Expect(f.final).NotTo(BeNil())
	})
})
