import { gql } from '@apollo/client'

export const GET_USERS = gql`
  query GetUsers($limit: Int, $offset: Int) {
    users(limit: $limit, offset: $offset) {
      id
      name
      email
      phone
      createdAt
      updatedAt
    }
  }
`

export const GET_PRODUCTS = gql`
  query GetProducts($limit: Int, $offset: Int, $category: String) {
    products(limit: $limit, offset: $offset, category: $category) {
      id
      name
      description
      price
      category
      stockQuantity
      createdAt
      updatedAt
    }
  }
`

export const GET_ORDERS = gql`
  query GetOrders($userId: ID, $limit: Int, $offset: Int, $status: String) {
    orders(userId: $userId, limit: $limit, offset: $offset, status: $status) {
      id
      userId
      totalAmount
      status
      createdAt
      updatedAt
      items {
        productId
        productName
        quantity
        price
        subtotal
      }
    }
  }
`

export const CREATE_USER = gql`
  mutation CreateUser($input: CreateUserInput!) {
    createUser(input: $input) {
      id
      name
      email
      phone
      createdAt
      updatedAt
    }
  }
`

export const CREATE_PRODUCT = gql`
  mutation CreateProduct($input: CreateProductInput!) {
    createProduct(input: $input) {
      id
      name
      description
      price
      category
      stockQuantity
      createdAt
      updatedAt
    }
  }
`

export const CREATE_ORDER = gql`
  mutation CreateOrder($input: CreateOrderInput!) {
    createOrder(input: $input) {
      id
      userId
      totalAmount
      status
      createdAt
      updatedAt
      items {
        productId
        productName
        quantity
        price
        subtotal
      }
    }
  }
`