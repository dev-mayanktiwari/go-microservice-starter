import { useState } from 'react'
import UserList from '../components/UserList'
import ProductList from '../components/ProductList'
import OrderList from '../components/OrderList'

export default function Home() {
  const [activeTab, setActiveTab] = useState<'users' | 'products' | 'orders'>('users')

  return (
    <div className="container mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold text-gray-900 mb-8">
        Microservices Dashboard
      </h1>
      
      <div className="mb-8">
        <nav className="flex space-x-8">
          <button
            onClick={() => setActiveTab('users')}
            className={`py-2 px-4 font-medium text-sm rounded-lg ${
              activeTab === 'users'
                ? 'bg-blue-100 text-blue-700'
                : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            Users
          </button>
          <button
            onClick={() => setActiveTab('products')}
            className={`py-2 px-4 font-medium text-sm rounded-lg ${
              activeTab === 'products'
                ? 'bg-blue-100 text-blue-700'
                : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            Products
          </button>
          <button
            onClick={() => setActiveTab('orders')}
            className={`py-2 px-4 font-medium text-sm rounded-lg ${
              activeTab === 'orders'
                ? 'bg-blue-100 text-blue-700'
                : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            Orders
          </button>
        </nav>
      </div>

      <div className="bg-white rounded-lg shadow-lg p-6">
        {activeTab === 'users' && <UserList />}
        {activeTab === 'products' && <ProductList />}
        {activeTab === 'orders' && <OrderList />}
      </div>
    </div>
  )
}