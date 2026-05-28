package main

import (
	"context"
	"log"
	"net"
	"sync"

	"zad14/internal/aggregator"

	"github.com/apache/arrow/go/v14/arrow"
	"github.com/apache/arrow/go/v14/arrow/array"
	"github.com/apache/arrow/go/v14/arrow/flight"
	"github.com/apache/arrow/go/v14/arrow/memory"
	"google.golang.org/grpc"
)

// FlightServer реализует Arrow Flight сервер
type FlightServer struct {
	flight.BaseFlightServer
	aggregationChan chan *aggregator.WindowAggregation
	aggregations    []*aggregator.WindowAggregation
	mu              sync.Mutex
}

// NewFlightServer создает новый Flight сервер
func NewFlightServer(aggregationChan chan *aggregator.WindowAggregation) *FlightServer {
	return &FlightServer{
		aggregationChan: aggregationChan,
		aggregations:    make([]*aggregator.WindowAggregation, 0),
	}
}

// GetSchema возвращает схему для flight данных
func (s *FlightServer) GetSchema(ctx context.Context, req *flight.FlightDescriptor) (*flight.SchemaResult, error) {
	return &flight.SchemaResult{Schema: flight.SerializeSchema(s.CreateSchema(), memory.NewGoAllocator())}, nil
}

// CreateSchema создает Arrow схему для агрегированных данных логов
func (s *FlightServer) CreateSchema() *arrow.Schema {
	return arrow.NewSchema(
		[]arrow.Field{
			{Name: "window_start", Type: arrow.FixedWidthTypes.Timestamp_us, Nullable: false},
			{Name: "window_end", Type: arrow.FixedWidthTypes.Timestamp_us, Nullable: false},
			{Name: "record_count", Type: arrow.PrimitiveTypes.Int64, Nullable: false},
			{Name: "avg_response_time", Type: arrow.PrimitiveTypes.Float64, Nullable: false},
			{Name: "total_response_time", Type: arrow.PrimitiveTypes.Int64, Nullable: false},
			{Name: "status_2xx", Type: arrow.PrimitiveTypes.Int64, Nullable: false},
			{Name: "status_4xx", Type: arrow.PrimitiveTypes.Int64, Nullable: false},
			{Name: "status_5xx", Type: arrow.PrimitiveTypes.Int64, Nullable: false},
		},
		nil,
	)
}

// ListFlights отображает доступные flights
func (s *FlightServer) ListFlights(req *flight.Criteria, stream flight.FlightService_ListFlightsServer) error {
	info := &flight.FlightInfo{
		FlightDescriptor: &flight.FlightDescriptor{
			Type: 1, // FlightDescriptor.Type_PATH
			Path: []string{"aggregated_logs"},
		},
		TotalRecords: -1,
		TotalBytes:   -1,
		Endpoint: []*flight.FlightEndpoint{
			{
				Ticket: &flight.Ticket{Ticket: []byte("aggregated_logs")},
			},
		},
	}

	return stream.Send(info)
}

// GetFlightInfo возвращает информацию о конкретном flight
func (s *FlightServer) GetFlightInfo(ctx context.Context, req *flight.FlightDescriptor) (*flight.FlightInfo, error) {
	return &flight.FlightInfo{
		FlightDescriptor: req,
		TotalRecords:     -1,
		TotalBytes:       -1,
		Endpoint: []*flight.FlightEndpoint{
			{
				Ticket: &flight.Ticket{Ticket: []byte("aggregated_logs")},
			},
		},
	}, nil
}

// DoGet реализует потоковую передачу данных
func (s *FlightServer) DoGet(ticket *flight.Ticket, stream flight.FlightService_DoGetServer) error {
	log.Println("[Arrow Flight] Клиент подключен, отправляем агрегации...")

	// Получаем текущие агрегации
	s.mu.Lock()
	aggregations := make([]*aggregator.WindowAggregation, len(s.aggregations))
	copy(aggregations, s.aggregations)
	s.aggregations = make([]*aggregator.WindowAggregation, 0)
	s.mu.Unlock()

	if len(aggregations) == 0 {
		log.Println("[Arrow Flight] Нет агрегаций для отправки")
		return nil
	}

	// Создаём RecordBatch из агрегаций
	recordBatch, err := s.createRecordBatch(aggregations)
	if err != nil {
		return err
	}
	defer recordBatch.Release()

	// Создаем writer для потоковой отправки
	wr := flight.NewRecordWriter(stream)
	defer wr.Close()

	return wr.Write(recordBatch)
}

// createRecordBatch создаёт Arrow RecordBatch из агрегаций
func (s *FlightServer) createRecordBatch(aggregations []*aggregator.WindowAggregation) (arrow.Record, error) {
	pool := memory.NewGoAllocator()
	schema := s.CreateSchema()
	builder := array.NewRecordBuilder(pool, schema)
	defer builder.Release()

	// Заполняем данными
	for _, agg := range aggregations {
		builder.Field(0).(*array.TimestampBuilder).Append(arrow.Timestamp(agg.WindowStart.UnixMicro()))
		builder.Field(1).(*array.TimestampBuilder).Append(arrow.Timestamp(agg.WindowEnd.UnixMicro()))
		builder.Field(2).(*array.Int64Builder).Append(int64(agg.RecordCount))
		builder.Field(3).(*array.Float64Builder).Append(agg.AvgResponseTime)
		builder.Field(4).(*array.Int64Builder).Append(int64(agg.TotalResponseTime))

		status2xx := int64(0)
		if count, exists := agg.StatusCodes["2xx"]; exists {
			status2xx = int64(count)
		}
		builder.Field(5).(*array.Int64Builder).Append(status2xx)

		status4xx := int64(0)
		if count, exists := agg.StatusCodes["4xx"]; exists {
			status4xx = int64(count)
		}
		builder.Field(6).(*array.Int64Builder).Append(status4xx)

		status5xx := int64(0)
		if count, exists := agg.StatusCodes["5xx"]; exists {
			status5xx = int64(count)
		}
		builder.Field(7).(*array.Int64Builder).Append(status5xx)
	}

	record := builder.NewRecord()
	log.Printf("[Arrow Flight] Создан RecordBatch с %d строками, %d колонками\n",
		record.NumRows(), record.NumCols())

	return record, nil
}

// AddAggregation добавляет агрегацию в буфер
func (s *FlightServer) AddAggregation(agg *aggregator.WindowAggregation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.aggregations = append(s.aggregations, agg)
	log.Printf("[Arrow Flight] Добавлена агрегация, всего: %d\n", len(s.aggregations))
}

// StartFlightServer запускает Arrow Flight сервер
func StartFlightServer(aggregationChan chan *aggregator.WindowAggregation, port string) {
	server := NewFlightServer(aggregationChan)

	// Запускаем горутину для сбора агрегаций
	go func() {
		for agg := range aggregationChan {
			server.AddAggregation(agg)
		}
	}()

	// Настраиваем gRPC
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("[Arrow Flight] Ошибка при прослушивании: %v", err)
	}

	grpcServer := grpc.NewServer()
	flight.RegisterFlightServiceServer(grpcServer, server)

	log.Printf("[Arrow Flight] Сервер запущен на порту %s", port)
	log.Printf("[Arrow Flight] Строка подключения: grpc://localhost:%s", port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("[Arrow Flight] Ошибка при запуске сервера: %v", err)
	}
}
