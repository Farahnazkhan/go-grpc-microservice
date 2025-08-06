package main

import (
	"context"
	"log"
	"time"

	pb "github.com/farahnazkhan/go-grpc-microservice/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to the gRPC server
	conn, err := grpc.NewClient("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Create a client
	client := pb.NewUserServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	// Test Health Check
	log.Println("Testing Health Check...")
	healthResp, err := client.HealthCheck(ctx, &pb.HealthCheckRequest{})
	if err != nil {
		log.Fatalf("Health check failed: %v", err)
	}
	log.Printf("Health Check Response: %+v", healthResp)

	// Test Create User
	log.Println("Creating a user...")
	createResp, err := client.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  "John Doe",
		Email: "john.doe@example.com",
	})
	if err != nil {
		log.Fatalf("Create user failed: %v", err)
	}
	log.Printf("Created User: %+v", createResp.User)

	// Test Get User
	log.Printf("Getting user with ID: %d", createResp.User.Id)
	getResp, err := client.GetUser(ctx, &pb.GetUserRequest{
		Id: createResp.User.Id,
	})
	if err != nil {
		log.Fatalf("Get user failed: %v", err)
	}
	log.Printf("Retrieved User: %+v", getResp.User)

	// Test Update User
	log.Printf("Updating user with ID: %d", createResp.User.Id)
	updateResp, err := client.UpdateUser(ctx, &pb.UpdateUserRequest{
		Id:    createResp.User.Id,
		Name:  "John Smith",
		Email: "john.smith@example.com",
	})
	if err != nil {
		log.Fatalf("Update user failed: %v", err)
	}
	log.Printf("Updated User: %+v", updateResp.User)

	// Test List Users
	log.Println("Listing users...")
	listResp, err := client.ListUsers(ctx, &pb.ListUsersRequest{
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		log.Fatalf("List users failed: %v", err)
	}
	log.Printf("Listed %d users (total: %d)", len(listResp.Users), listResp.TotalCount)
	for i, user := range listResp.Users {
		log.Printf("  %d. %s (%s)", i+1, user.Name, user.Email)
	}

	// Test Delete User
	log.Printf("Deleting user with ID: %d", createResp.User.Id)
	deleteResp, err := client.DeleteUser(ctx, &pb.DeleteUserRequest{
		Id: createResp.User.Id,
	})
	if err != nil {
		log.Fatalf("Delete user failed: %v", err)
	}
	log.Printf("Delete successful: %v", deleteResp.Success)

	log.Println("All tests completed successfully!")
}
