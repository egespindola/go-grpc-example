package service

import (
	"context"
	"io"

	"github.com/egespindola/go-grpc-example/internal/database"
	"github.com/egespindola/go-grpc-example/internal/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CategoryService struct {
	categoryDB *database.Category
	pb.UnimplementedCategoryServiceServer
}

func NewCategoryService(categoryDB *database.Category) *CategoryService {
	return &CategoryService{
		categoryDB: categoryDB,
	}
}

func (c *CategoryService) CreateCategory(ctx context.Context, in *pb.CreateCategoryRequest) (*pb.CategoryResponse, error) {
	category, err := c.categoryDB.CreateCategory(in.Name, in.Description)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create category: %v", err)
	}

	return &pb.CategoryResponse{
		Category: &pb.Category{
			Id:          category.ID,
			Name:        category.Name,
			Description: category.Description,
		},
	}, nil
}

func (c *CategoryService) GetCategories(ctx context.Context, in *pb.Blank) (*pb.CategoryList, error) {
	categories, err := c.categoryDB.GetCategories()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get categories: %v", err)
	}

	pbCategories := make([]*pb.Category, len(categories))
	for i, category := range categories {
		pbCategories[i] = &pb.Category{
			Id:          category.ID,
			Name:        category.Name,
			Description: category.Description,
		}
	}

	return &pb.CategoryList{
		Categories: pbCategories,
	}, nil
}

func (c *CategoryService) GetCategory(ctx context.Context, in *pb.CategoryIdRequest) (*pb.Category, error) {
	category, err := c.categoryDB.GetByID(in.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get category: %v", err)
	}

	return &pb.Category{
		Id:          category.ID,
		Name:        category.Name,
		Description: category.Description,
	}, nil
}

/*
* CreateCategoryStream allows the client to send multiple categories in a single request and receive a list of categories in response when finishing.
 */
func (c *CategoryService) CreateCategoryStream(stream pb.CategoryService_CreateCategoryStreamServer) error {
	categories := &pb.CategoryList{}
	for {
		category, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(categories)
		}
		if err != nil {
			return err
		}

		categoryResult, err := c.categoryDB.CreateCategory(category.Name, category.Description)
		if err != nil {
			return err
		}
		categories.Categories = append(categories.Categories, &pb.Category{
			Id:          categoryResult.ID,
			Name:        categoryResult.Name,
			Description: categoryResult.Description,
		})
	}
}

func (c *CategoryService) CreateCategoryStreamBidirectional(stream pb.CategoryService_CreateCategoryStreamBidirectionalServer) error {
	for {
		category, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		categoryResult, err := c.categoryDB.CreateCategory(category.Name, category.Description)
		if err != nil {
			return err
		}
		err = stream.Send(&pb.Category{
			Id:          categoryResult.ID,
			Name:        categoryResult.Name,
			Description: categoryResult.Description,
		})
		if err != nil {
			return err
		}
	}
}
