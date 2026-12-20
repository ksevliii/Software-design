package broker

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

const PaymentRequestedQueue = "payment.requested"
const PaymentResultQueue = "payment.result"

func Publish(ctx context.Context, conn *amqp.Connection, queue string, messageID string, payload []byte) error {
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open RabbitMQ channel: %w", err)
	}
	defer ch.Close()
	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue %q: %w", queue, err)
	}
	if err := ch.Confirm(false); err != nil {
		return fmt.Errorf("enable publisher confirms: %w", err)
	}
	returned := ch.NotifyReturn(make(chan amqp.Return, 1))
	confirmation, err := ch.PublishWithDeferredConfirmWithContext(
		ctx, "", queue, true, false,
		amqp.Publishing{ContentType: "application/json", DeliveryMode: amqp.Persistent, MessageId: messageID, Body: payload},
	)
	if err != nil {
		return fmt.Errorf("publish message %q: %w", messageID, err)
	}
	ack, err := confirmation.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("wait for confirmation of %q: %w", messageID, err)
	}
	if !ack {
		return fmt.Errorf("RabbitMQ rejected message %q", messageID)
	}
	select {
	case message, ok := <-returned:
		if ok {
			return fmt.Errorf("route message %q to %q: %s", messageID, queue, message.ReplyText)
		}
	default:
	}
	return nil
}
