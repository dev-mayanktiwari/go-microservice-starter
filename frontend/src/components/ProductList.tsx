import { useQuery } from '@apollo/client'
import { GET_PRODUCTS } from '../graphql/queries'

interface Product {
  id: string
  name: string
  description: string
  price: number
  category: string
  stockQuantity: number
  createdAt: string
  updatedAt: string
}

export default function ProductList() {
  const { loading, error, data } = useQuery(GET_PRODUCTS, {
    variables: { limit: 10, offset: 0 }
  })

  if (loading) return <div className="text-center py-4">Loading products...</div>
  if (error) return <div className="text-red-600 py-4">Error: {error.message}</div>

  const products: Product[] = data?.products || []

  return (
    <div>
      <h2 className="text-2xl font-bold text-gray-900 mb-6">Products</h2>
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {products.map((product) => (
          <div key={product.id} className="bg-white border border-gray-200 rounded-lg p-6 hover:shadow-lg transition-shadow">
            <h3 className="text-lg font-semibold text-gray-900 mb-2">
              {product.name}
            </h3>
            <p className="text-gray-600 mb-3 line-clamp-3">
              {product.description}
            </p>
            <div className="flex justify-between items-center mb-2">
              <span className="text-2xl font-bold text-green-600">
                ${product.price.toFixed(2)}
              </span>
              <span className="text-sm text-gray-500">
                Stock: {product.stockQuantity}
              </span>
            </div>
            <div className="flex justify-between items-center">
              <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                {product.category}
              </span>
              <span className="text-xs text-gray-400">
                {new Date(product.createdAt).toLocaleDateString()}
              </span>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}