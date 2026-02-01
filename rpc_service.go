package main

import (
	"context"
	"strconv"
	"time"

	"github.com/hiderx/grpc_bookstore/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"
)

type server struct {
	proto.UnimplementedBookStoreServer
	store *BookStore
}

func (s *server) ListShelves(context.Context, *emptypb.Empty) (*proto.ListShelvesResponse, error) {
	shelves, err := s.store.ListShelves()
	if err == gorm.ErrRecordNotFound {
		return &proto.ListShelvesResponse{}, nil
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	var protoShelves []*proto.Shelf
	for _, shelf := range shelves {
		protoShelves = append(protoShelves, &proto.Shelf{
			Id:    uint32(shelf.ID),
			Theme: shelf.Theme,
			Size:  int64(shelf.Size),
		})
	}
	return &proto.ListShelvesResponse{Shelves: protoShelves}, nil
}
func (s *server) CreateShelf(ctx context.Context, req *proto.CreateShelfRequest) (*proto.Shelf, error) {
	if len(req.GetShelf().GetTheme()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "theme is required")
	}
	if req.GetShelf().GetSize() == 0 {
		return nil, status.Error(codes.InvalidArgument, "size is required")
	}
	shelf := Shelf{
		Theme: req.GetShelf().GetTheme(),
		Size:  req.GetShelf().GetSize(),
	}
	if err := s.store.CreateShelf(&shelf); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &proto.Shelf{
		Id:    uint32(shelf.ID),
		Theme: shelf.Theme,
		Size:  int64(shelf.Size),
	}, nil
}
func (s *server) GetShelf(ctx context.Context, req *proto.GetShelfRequest) (*proto.Shelf, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	shelf, err := s.store.GetShelf(uint(req.GetId()))
	if err == gorm.ErrRecordNotFound {
		return nil, status.Error(codes.NotFound, "shelf not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &proto.Shelf{
		Id:    uint32(shelf.ID),
		Theme: shelf.Theme,
		Size:  int64(shelf.Size),
	}, nil
}
func (s *server) DeleteShelf(ctx context.Context, req *proto.DeleteShelfRequest) (*emptypb.Empty, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	err := s.store.DeleteShelf(uint(req.GetId()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}
func (s *server) ListBooks(ctx context.Context, req *proto.ListBooksRequest) (*proto.ListBooksResponse, error) {
	if req.GetShelfId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "shelf id is required")
	}
	if _, err := s.store.GetShelf(uint(req.GetShelfId())); err != nil {
		return nil, status.Error(codes.NotFound, "shelf not found")
	}
	token := req.GetPageToken()
	nextID := uint(0)
	pageSize := 2 // default page size
	if token != "" {
		page := Token(token).Decode()
		if !page.IsValid() {
			return nil, status.Error(codes.InvalidArgument, "invalid page token")
		}
		// string to uint
		nID, err := strconv.Atoi(page.NextID)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid page token")
		}
		nextID = uint(nID)
		if page.PageSize > 0 {
			pageSize = int(page.PageSize)
		}
	}

	books, err := s.store.ListBooks(uint(req.GetShelfId()), nextID, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	var protoBooks []*proto.Book
	for _, book := range books {
		protoBooks = append(protoBooks, &proto.Book{
			Id:      uint32(book.ID),
			Title:   book.Title,
			Author:  book.Author,
			ShelfId: uint32(book.ShelfID),
		})
	}

	nextPageToken := ""
	if len(books) == pageSize {
		lastBook := books[len(books)-1]
		nextPage := Page{
			NextID:        strconv.FormatUint(uint64(lastBook.ID+1), 10),
			NextTimeAtUTC: time.Now().Unix(),
			PageSize:      int64(pageSize),
		}
		nextPageToken = string(nextPage.Encode())
	}

	return &proto.ListBooksResponse{Books: protoBooks, NextPageToken: nextPageToken}, nil
}
func (s *server) CreateBook(ctx context.Context, req *proto.CreateBookRequest) (*proto.Book, error) {
	if req.GetBook() == nil {
		return nil, status.Error(codes.InvalidArgument, "book is required")
	}
	if req.GetBook().GetTitle() == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}
	if req.GetBook().GetAuthor() == "" {
		return nil, status.Error(codes.InvalidArgument, "author is required")
	}
	if req.GetBook().GetShelfId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "shelf id is required")
	}
	if _, err := s.store.GetShelf(uint(req.GetBook().GetShelfId())); err != nil {
		return nil, status.Error(codes.NotFound, "shelf not found")
	}
	book := Book{
		Title:   req.GetBook().GetTitle(),
		Author:  req.GetBook().GetAuthor(),
		ShelfID: uint(req.GetBook().GetShelfId()),
	}
	if err := s.store.CreateBook(&book); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &proto.Book{
		Id:      uint32(book.ID),
		Title:   book.Title,
		Author:  book.Author,
		ShelfId: uint32(book.ShelfID),
	}, nil
}
func (s *server) GetBook(ctx context.Context, req *proto.GetBookRequest) (*proto.Book, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	book, err := s.store.GetBook(uint(req.GetId()))
	if err == gorm.ErrRecordNotFound {
		return nil, status.Error(codes.NotFound, "book not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &proto.Book{
		Id:      uint32(book.ID),
		Title:   book.Title,
		Author:  book.Author,
		ShelfId: uint32(book.ShelfID),
	}, nil
}
func (s *server) DeleteBook(ctx context.Context, req *proto.DeleteBookRequest) (*emptypb.Empty, error) {
	if req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	err := s.store.DeleteBook(uint(req.GetId()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &emptypb.Empty{}, nil
}
