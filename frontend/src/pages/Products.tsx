//@pages:products-begin
import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import ProductCard from '@/components/ProductCard'
import Loading from '@/components/Loading'
import { Product, Category } from '@/types'
import { productApi, categoryApi } from '@/services/api'

export default function Products() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [products, setProducts] = useState<Product[]>([])
  const [categories, setCategories] = useState<Category[]>([])
  const [loading, setLoading] = useState(true)
  const [total, setTotal] = useState(0)
  
  const page = parseInt(searchParams.get('page') || '1')
  const limit = 12
  const categoryId = searchParams.get('category_id') || ''

  useEffect(() => {
    loadCategories()
  }, [])

  useEffect(() => {
    loadProducts()
  }, [page, categoryId])

  const loadCategories = async () => {
    try {
      const { data } = await categoryApi.list()
      setCategories(data.data || [])
    } catch (error) {
      console.error('Failed to load categories:', error)
    }
  }

  const loadProducts = async () => {
    setLoading(true)
    try {
      const params: any = { page, limit }
      if (categoryId) params.category_id = categoryId

      const { data } = await productApi.list(params)
      setProducts(data.data.products || [])
      setTotal(data.data.total || 0)
    } catch (error) {
      console.error('Failed to load products:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleCategoryChange = (catId: string) => {
    const params = new URLSearchParams(searchParams)
    if (catId) {
      params.set('category_id', catId)
    } else {
      params.delete('category_id')
    }
    params.set('page', '1')
    setSearchParams(params)
  }

  const totalPages = Math.ceil(total / limit)

  return (
    <div className="min-h-screen bg-gray-50 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <h1 className="text-3xl font-bold text-gray-900 mb-8">Semua Produk</h1>

        <div className="flex flex-col lg:flex-row gap-8">
          {/* Sidebar - Categories */}
          <div className="lg:w-64 flex-shrink-0">
            <div className="bg-white rounded-lg shadow-md p-6">
              <h3 className="font-semibold text-lg mb-4">Kategori</h3>
              <div className="space-y-2">
                <button
                  onClick={() => handleCategoryChange('')}
                  className={`block w-full text-left px-3 py-2 rounded transition ${
                    !categoryId ? 'bg-primary text-white' : 'hover:bg-gray-100'
                  }`}
                >
                  Semua Produk
                </button>
                {categories.map((category) => (
                  <button
                    key={category.id}
                    onClick={() => handleCategoryChange(category.id)}
                    className={`block w-full text-left px-3 py-2 rounded transition ${
                      categoryId === category.id ? 'bg-primary text-white' : 'hover:bg-gray-100'
                    }`}
                  >
                    {category.name}
                  </button>
                ))}
              </div>
            </div>
          </div>

          {/* Products Grid */}
          <div className="flex-1">
            {loading ? (
              <Loading />
            ) : products.length === 0 ? (
              <div className="text-center py-16">
                <p className="text-gray-500 text-lg">Tidak ada produk ditemukan</p>
              </div>
            ) : (
              <>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 mb-8">
                  {products.map((product) => (
                    <ProductCard key={product.id} product={product} />
                  ))}
                </div>

                {/* Pagination */}
                {totalPages > 1 && (
                  <div className="flex justify-center gap-2">
                    {Array.from({ length: totalPages }, (_, i) => i + 1).map((p) => (
                      <button
                        key={p}
                        onClick={() => {
                          const params = new URLSearchParams(searchParams)
                          params.set('page', p.toString())
                          setSearchParams(params)
                        }}
                        className={`px-4 py-2 rounded transition ${
                          page === p
                            ? 'bg-primary text-white'
                            : 'bg-white text-gray-700 hover:bg-gray-100'
                        }`}
                      >
                        {p}
                      </button>
                    ))}
                  </div>
                )}
              </>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
//@pages:products-end
