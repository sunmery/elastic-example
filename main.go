package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"connectrpc.com/connect"
	connectcors "connectrpc.com/cors"
	"connectrpc.com/validate"
	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
	"github.com/rs/cors"
	v1 "github.com/sunmery/elastic-example/api/product/v1"
	"github.com/sunmery/elastic-example/api/product/v1/productv1connect"
	"github.com/sunmery/elastic-example/biz"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// InitES https://www.elastic.co/docs/reference/elasticsearch/clients/go/examples
func InitES() *elasticsearch.TypedClient {
	cfg := elasticsearch.Config{
		Addresses: []string{"http://example.com:9200"},
		// Username:  "Username",
		// Password:  "Password",
		// CloudID:   "",
		// APIKey:    "",
		Logger: &elastictransport.ColorLogger{Output: os.Stdout},
	}

	es, err := elasticsearch.NewTypedClient(cfg)
	if err != nil {
		panic(err)
	}
	log.Println(elasticsearch.Version)
	log.Println(es.Info())
	log.Println(es.Transport.(*elastictransport.Client).URLs())
	log.Println("server running")
	return es
}

type ProductServer struct {
	es *elasticsearch.TypedClient
}

func NewProductServer(es *elasticsearch.TypedClient) *ProductServer {
	return &ProductServer{es: es}
}

func (p ProductServer) GetProduct(ctx context.Context, c *connect.Request[v1.GetProductRequest]) (*connect.Response[v1.GetProductResponse], error) {
	searchFidles := []string{
		"product_name",
		"categoryName",
		"description",
		"attributes.*",
	}

	res, err := p.es.Search().Index(c.Msg.Index).Request(&search.Request{
		Query: &types.Query{
			MultiMatch: &types.MultiMatchQuery{
				Query: c.Msg.Name,
				Fields: searchFidles,
			},
		},
	}).Do(ctx)
	if err != nil {
		return nil, err
	}

	var v1Products []*v1.Product // 存放 Protobuf 格式的商品列表
	for _, hit := range res.Hits.Hits {
		var bizProduct biz.Product
		if err := json.Unmarshal(hit.Source_, &bizProduct); err != nil {
			log.Printf("解析文档失败:%v", err)
			continue
		}
		v1Product := bizToV1Product(&bizProduct)
		v1Products = append(v1Products, v1Product)

		fmt.Printf("文档ID: %d, 评分: %f\n", hit.Id_, *hit.Score_)
		fmt.Printf("商品名称: %s, 价格: %.2f\n", bizProduct.ProductName, bizProduct.Price)
	}
	fmt.Printf("成功解析 %d 个商品\n", len(v1Products))

	return connect.NewResponse(&v1.GetProductResponse{Products: v1Products}), nil
}

func main() {
	es := InitES()

	Producter := NewProductServer(es)

	// // 创建示例商品
	// product := &biz.Product{
	// 	ID:           "prod_001",
	// 	Name:         "苹果iPhone 15 Pro Max 256GB 原色钛金属",
	// 	Description:  "苹果最新款旗舰手机，搭载A17 Pro芯片，钛金属机身",
	// 	Price:        8999.00,
	// 	Status:       "上架",
	// 	MerchantID:   "merchant_001",
	// 	CategoryID:   1,
	// 	CategoryName: "手机数码",
	// 	Images: []biz.ProductImage{
	// 		{
	// 			URL:       "https://example.com/images/cover.jpg",
	// 			Type:      "cover",
	// 			SortOrder: 1,
	// 			AltText:   "iPhone 15 Pro Max 正面图",
	// 		},
	// 		{
	// 			URL:       "https://example.com/images/detail1.jpg",
	// 			Type:      "detail",
	// 			SortOrder: 2,
	// 			AltText:   "iPhone 15 Pro Max 背面图",
	// 		},
	// 	},
	// 	CoverImage: "https://example.com/images/cover.jpg",
	// 	Attributes: []biz.ProductAttribute{
	// 		{
	// 			Key:   "颜色",
	// 			Value: "原色钛金属",
	// 		},
	// 		{
	// 			Key:   "存储容量",
	// 			Value: "256GB",
	// 		},
	// 	},
	// 	SalesCount:  150,
	// 	RatingScore: 4.8,
	// 	CreatedAt:   time.Now(),
	// 	UpdatedAt:   time.Now(),
	// }
	//
	// // 创建单个商品
	// err := CreateProduct(es, product)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// err1 := Exists(es, "products", "prod_001")
	// if err1 != nil {
	// 	return
	// }

	mux := http.NewServeMux()
	path, handler := productv1connect.NewProductServiceHandler(
		Producter,
		// Validation via Protovalidate is almost always recommended
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(path, handler)

	// CORS 配置
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   connectcors.AllowedMethods(),
		AllowedHeaders:   connectcors.AllowedHeaders(),
		ExposedHeaders:   connectcors.ExposedHeaders(),
		MaxAge:           7200,
		AllowCredentials: false,
	})

	// 创建处理器链：监控中间件 -> CORS -> HTTP/2
	handlerChain := corsHandler.Handler(mux)

	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      "localhost:8080",
		Handler:      h2c.NewHandler(handlerChain, &http2.Server{}),
		Protocols: p,
	}
	s.ListenAndServe()
}
// bizToV1Product 用于将 biz.Product 转换为 v1.Product (Protobuf 类型)
// 这个函数假设 v1.Product 结构体已经由 Protobuf 编译器生成。
func bizToV1Product(bp *biz.Product) *v1.Product {
	// 转换嵌套结构体 Image
	v1Images := make([]*v1.ProductImage, len(bp.Images))
	for i, img := range bp.Images {
		v1Images[i] = &v1.ProductImage{
			Url: img.URL,
			Type: img.Type,
			SortOrder: int32(img.SortOrder),
			AltText: img.AltText,
		}
	}

	// 转换嵌套结构体 Attribute
	// v1Attributes := make([]*v1.ProductAttribute, len(bp.Attributes))
	// for i, attr := range bp.Attributes {
	// 	v1Attributes[i] = &v1.ProductAttribute{
	// 		Key: attr.Key,
	// 		Value: attr.Value,
	// 	}
	// }

	return &v1.Product{
		Id: strconv.FormatInt(bp.ProductId, 10),
		Name:         bp.ProductName,
		NameSuggest:  bp.NameSuggest,
		Description:  bp.Description,
		Price:        bp.Price,
		Status:       bp.Status,
		MerchantId:   bp.MerchantID,
		CategoryId:   int32(bp.CategoryID), // int 转换为 int32
		CategoryName: bp.CategoryName,
		Images:       v1Images,
		CoverImage:   bp.CoverImage,
		Attributes: bp.Attributes,
		SalesCount: int32(bp.SalesCount), // int 转换为 int32
		RatingScore: bp.RatingScore,
		CreatedAt: timestamppb.New(bp.CreatedAt),
		UpdatedAt: timestamppb.New(bp.UpdatedAt),
	}
}
func CreateProduct(client *elasticsearch.TypedClient, product *biz.Product) error {
	ctx := context.Background()

	// 准备搜索建议数据
	// product.NameSuggest = generateSuggestions(product.ProductName)

	// 创建文档
	_, err := client.Index("products").
		Id(strconv.FormatInt(product.ProductId, 10)).
		Request(product).
		Do(ctx)
	if err != nil {
		return fmt.Errorf("创建商品失败: %w", err)
	}

	fmt.Printf("商品创建成功: %s\n", product.ProductId)
	return nil
}

func Exists(client *elasticsearch.TypedClient, index, id string) error {
	// 索引是否存在
	if exists, err := client.Exists(index, id).IsSuccess(nil); exists {
		// The document exists !
		log.Println("index")
		return nil
	} else if err != nil {
		// Handle error.
		log.Println("not index")
		return err
	}
	return nil
}

// // 生成搜索建议
// func generateSuggestions(name string) []string {
// 	// 这里可以添加更多的建议逻辑
// 	return []string{name}
// }
