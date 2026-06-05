package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	pb "scheduling-service/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	pb.UnimplementedSchedulingServiceServer
	mu                  sync.RWMutex
	classes             map[string]*pb.Class
	enrollments         map[string]map[string]string // classID -> customerID -> customerName
	customerEnrollments map[string]map[string]bool   // customerID -> set of classIDs
}

func newServer() *server {
	s := &server{
		classes:             make(map[string]*pb.Class),
		enrollments:         make(map[string]map[string]string),
		customerEnrollments: make(map[string]map[string]bool),
	}
	s.seedData()
	return s
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func (s *server) seedData() {
	classes := []*pb.Class{
		{
			Id:           generateID(),
			Name:         "Introduction to Yoga",
			Description:  "A beginner-friendly yoga class focusing on flexibility and mindfulness.",
			Instructor:   "Sarah Mitchell",
			StartTime:    "2026-06-10T09:00:00Z",
			EndTime:      "2026-06-10T10:00:00Z",
			Capacity:     20,
			EnrolledCount: 0,
		},
		{
			Id:           generateID(),
			Name:         "Advanced Pilates",
			Description:  "Strengthen your core and improve posture with advanced pilates techniques.",
			Instructor:   "James Rivera",
			StartTime:    "2026-06-10T11:00:00Z",
			EndTime:      "2026-06-10T12:00:00Z",
			Capacity:     15,
			EnrolledCount: 0,
		},
		{
			Id:           generateID(),
			Name:         "Spin Cycling",
			Description:  "High-intensity indoor cycling class for all fitness levels.",
			Instructor:   "Emily Chen",
			StartTime:    "2026-06-11T07:00:00Z",
			EndTime:      "2026-06-11T08:00:00Z",
			Capacity:     25,
			EnrolledCount: 0,
		},
		{
			Id:           generateID(),
			Name:         "Mindful Meditation",
			Description:  "Learn breathing techniques and guided meditation for stress relief.",
			Instructor:   "David Park",
			StartTime:    "2026-06-11T18:00:00Z",
			EndTime:      "2026-06-11T19:00:00Z",
			Capacity:     30,
			EnrolledCount: 0,
		},
	}

	for _, c := range classes {
		s.classes[c.Id] = c
		s.enrollments[c.Id] = make(map[string]string)
		// Small sleep to ensure unique nano IDs
		time.Sleep(1 * time.Millisecond)
	}
}

func (s *server) CreateClass(ctx context.Context, req *pb.CreateClassRequest) (*pb.Class, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := generateID()
	class := &pb.Class{
		Id:            id,
		Name:          req.Name,
		Description:   req.Description,
		Instructor:    req.Instructor,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		Capacity:      req.Capacity,
		EnrolledCount: 0,
	}

	s.classes[id] = class
	s.enrollments[id] = make(map[string]string)

	log.Printf("Created class: %s (id=%s)", class.Name, class.Id)
	return class, nil
}

func (s *server) GetClass(ctx context.Context, req *pb.GetClassRequest) (*pb.Class, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	class, ok := s.classes[req.ClassId]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "class %q not found", req.ClassId)
	}
	return class, nil
}

func (s *server) ListClasses(ctx context.Context, req *pb.ListClassesRequest) (*pb.ListClassesResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	classes := make([]*pb.Class, 0, len(s.classes))
	for _, c := range s.classes {
		classes = append(classes, c)
	}
	return &pb.ListClassesResponse{Classes: classes}, nil
}

func (s *server) EnrollCustomer(ctx context.Context, req *pb.EnrollRequest) (*pb.EnrollResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	class, ok := s.classes[req.ClassId]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "class %q not found", req.ClassId)
	}

	enrolled := s.enrollments[req.ClassId]
	if _, alreadyEnrolled := enrolled[req.CustomerId]; alreadyEnrolled {
		return nil, status.Errorf(codes.AlreadyExists, "customer %q is already enrolled in class %q", req.CustomerId, req.ClassId)
	}

	if class.EnrolledCount >= class.Capacity {
		return nil, status.Errorf(codes.ResourceExhausted, "class %q is full (capacity: %d)", req.ClassId, class.Capacity)
	}

	enrolled[req.CustomerId] = req.CustomerName
	class.EnrolledCount++

	if s.customerEnrollments[req.CustomerId] == nil {
		s.customerEnrollments[req.CustomerId] = make(map[string]bool)
	}
	s.customerEnrollments[req.CustomerId][req.ClassId] = true

	log.Printf("Enrolled customer %s (%s) in class %s", req.CustomerName, req.CustomerId, req.ClassId)
	return &pb.EnrollResponse{
		Success: true,
		Message: fmt.Sprintf("Successfully enrolled %s in %s", req.CustomerName, class.Name),
	}, nil
}

func (s *server) UnenrollCustomer(ctx context.Context, req *pb.UnenrollRequest) (*pb.UnenrollResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	class, ok := s.classes[req.ClassId]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "class %q not found", req.ClassId)
	}

	enrolled := s.enrollments[req.ClassId]
	if _, isEnrolled := enrolled[req.CustomerId]; !isEnrolled {
		return nil, status.Errorf(codes.NotFound, "customer %q is not enrolled in class %q", req.CustomerId, req.ClassId)
	}

	delete(enrolled, req.CustomerId)
	class.EnrolledCount--

	if s.customerEnrollments[req.CustomerId] != nil {
		delete(s.customerEnrollments[req.CustomerId], req.ClassId)
	}

	log.Printf("Unenrolled customer %s from class %s", req.CustomerId, req.ClassId)
	return &pb.UnenrollResponse{
		Success: true,
		Message: fmt.Sprintf("Successfully unenrolled customer %s from %s", req.CustomerId, class.Name),
	}, nil
}

func (s *server) GetCustomerSchedule(ctx context.Context, req *pb.GetCustomerScheduleRequest) (*pb.ListClassesResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	classIDs, ok := s.customerEnrollments[req.CustomerId]
	if !ok || len(classIDs) == 0 {
		return &pb.ListClassesResponse{Classes: []*pb.Class{}}, nil
	}

	classes := make([]*pb.Class, 0, len(classIDs))
	for classID := range classIDs {
		if class, exists := s.classes[classID]; exists {
			classes = append(classes, class)
		}
	}
	return &pb.ListClassesResponse{Classes: classes}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterSchedulingServiceServer(grpcServer, newServer())

	log.Println("scheduling-service listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
