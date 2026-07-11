package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tugas-mq/internal/models"

	amqp "github.com/rabbitmq/amqp091-go"
)

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func simulateNotification(channelName string, msg amqp.Delivery) {
	var order models.OrderNotification
	err := json.Unmarshal(msg.Body, &order)
	if err != nil {
		log.Printf("[%s] Error decoding message: %s", channelName, err)
		return
	}

	log.Printf("[%s] Memproses notifikasi untuk OrderID: %s...", channelName, order.OrderID)
	time.Sleep(2 * time.Second)
	log.Printf("[%s] Berhasil kirim notifikasi! (Seller: %s, Customer: %s, Produk: %s x%d)",
		channelName, order.SellerID, order.CustomerID, order.ProductName, order.Quantity)
}

func startWorker(ch *amqp.Channel, exchangeName, queueName, channelName string) {
	q, err := ch.QueueDeclare(queueName, false, false, false, false, nil)
	failOnError(err, "Failed to declare a queue")

	err = ch.QueueBind(q.Name, "", exchangeName, false, nil)
	failOnError(err, "Failed to bind a queue")

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	failOnError(err, "Failed to register a consumer")

	log.Printf(" [*] %s Worker siap menunggu pesan.", channelName)

	go func() {
		for d := range msgs {
			simulateNotification(channelName, d)
		}
	}()
}

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	defer ch.Close()

	err = ch.ExchangeDeclare("order_notifications", "fanout", true, false, false, false, nil)
	failOnError(err, "Failed to declare an exchange")

	startWorker(ch, "order_notifications", "sms_queue", "SMS")
	startWorker(ch, "order_notifications", "email_queue", "EMAIL")
	startWorker(ch, "order_notifications", "fcm_queue", "FCM-PUSH")

	forever := make(chan os.Signal, 1)
	signal.Notify(forever, os.Interrupt, syscall.SIGTERM)
	<-forever
	log.Println("Shutting down consumer...")
}
