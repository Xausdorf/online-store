FROM node:18-alpine as builder

WORKDIR /app

COPY package.json package-lock.json ./
COPY . .

RUN npm install
RUN npm run build

FROM nginx:alpine

COPY --from=builder /app/dist /usr/share/nginx/html
# COPY nginx.conf /etc/nginx/conf.d/default.conf # if needed for routing

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
