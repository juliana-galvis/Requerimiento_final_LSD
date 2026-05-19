package componentconexioncola

import (
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

type RabbitPublisher struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   amqp.Queue
}

type NotificacionCancion struct {
	Id        string `json:"id"`
	Titulo    string `json:"titulo"`
	Artista   string `json:"artista"`
	Genero    string `json:"genero"`
	FechaHora string `json:"fechaHora"`
	Frase     string `json:"frase"`
	Mensaje   string `json:"mensaje"`
}

func NewRabbitPublisher() (*RabbitPublisher, error) {
	// 1. Intentar la conexión física
	conn, err := amqp.Dial("amqp://admin:1234@192.168.18.32:5672/")
	if err != nil {
		return nil, fmt.Errorf("Error conectando a RabbitMQ: %v", err)
	}

	// 2. Abrir el canal de comunicación
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("Error abriendo canal: %v", err)
	}

	// 3. Declarar la cola (Segun la guía: notificaciones_audios)
	q, err := ch.QueueDeclare(
		"notificaciones_audios", // nombre de la cola
		false,                   // durable
		false,                   // delete when unused
		false,                   // exclusive
		false,                   // no-wait
		nil,                     // arguments
	)
	if err != nil {
		return nil, fmt.Errorf("Error declarando cola: %v", err)
	}

	// 4. RETORNO OBLIGATORIO: Aquí es donde se soluciona tu error
	return &RabbitPublisher{
		conn:    conn,
		channel: ch,
		queue:   q,
	}, nil
}

func (p *RabbitPublisher) PublicarNotificacion(msg NotificacionCancion) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("error convirtiendo mensaje a JSON: %v", err)
	}

	err = p.channel.Publish(
		"",
		p.queue.Name,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("error publicando mensaje: %v", err)
	}

	fmt.Println("✅ Notificación enviada a RabbitMQ:", string(body))
	return nil
}
