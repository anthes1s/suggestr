import {
  Body,
  Controller,
  Get,
  Post,
  Request,
  UseGuards,
} from '@nestjs/common';
import { AuthService } from './auth.service';
import { SignUpDTO } from './dto/sign-up.dto';
import { SignInDTO } from './dto/sign-in.dto';
import { AuthGuard } from './guards/auth.guard';
import { Request as ExpressRequest } from 'express';

// TODO: Add Google & Apple Authorization
// TODO: Add /refresh endpoint to refresh access token
// TODO: Keep refresh token in the database with expiry date of 7 days. If the refresh token expired, make sure reauth
@Controller('auth')
export class AuthController {
  constructor(private readonly auth: AuthService) {}

  @Post('/signup')
  async signUp(@Body() dto: SignUpDTO) {
    return this.auth.signUp(dto);
  }

  @Post('/signin')
  async signIn(@Body() dto: SignInDTO) {
    return this.auth.signIn(dto);
  }

  @UseGuards(AuthGuard)
  @Get('/refresh')
  async refresh(@Request() req: ExpressRequest) {
    return this.auth.refresh(req.user.id);
  }
}
